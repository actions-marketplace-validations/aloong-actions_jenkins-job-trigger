package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/avast/retry-go"
	"github.com/bndr/gojenkins"
	"github.com/spf13/cobra"
)

const (
	defaultJenkinsUrl      = "http://127.0.0.1:8080"
	defaultWait            = false
	defaultWaitPollSecond  = 10
	defaultWaitMaxAttempts = 60
	desc                   = `This command triggers Jenkins job.

You can specify the '--job'/'-j' flag to determine the name of the Jenkins job to run.
To passing job parameters, use either the '--params'/'-p' flag in key=value format,
can specify multiple or separate parameters with commas: foo=bar,baz=qux.
You can also use the '--params-json'/'-P' passing JSON format parameters from the command line.

  $ jenkins-trigger -j myjob
  $ jenkins-trigger -j myjob -p foo=bar -p baz=qux
  $ jenkins-trigger -j myjob -p foo=bar,baz=qux
  $ jenkins-trigger -j myjob -P '{"foo":"bar","baz":"qux"}'

You can specify the '--jenkins-url' flag to set the url of the Jenkins server,
and '--jenkins-user'/'--jenkins-pat' flag to set the user and personal access token (PAT)
if the Jenkins server requires auth to access.

  $ jenkins-trigger -j myjob --jenkins-url http://myjenkins.com:8080 --jenkins-user me --jenkins-pat mytoken

You can specify the '--wait' flag to waiting for the job complete, and return the results.
Use '--poll-time' flag (in duration format) to set how often to poll the jenkins server for results.
Use '--max-attempts' flag to set the max count of polling for results.

  $ jenkins-trigger -j myjob --wait
  $ jenkins-trigger -j myjob --wait --poll-time 10s --max-attempts 60
`
)

func main() {
	c := config{
		Jenkins: jenkins{
			Url: defaultJenkinsUrl,
		},
		Job: job{},
		Wait: wait{
			Enabled:     defaultWait,
			PollTime:    defaultWaitPollSecond * time.Second,
			MaxAttempts: defaultWaitMaxAttempts,
		},
	}

	params := params{}
	cmd := &cobra.Command{
		Use:          "jenkins-trigger",
		Short:        "Trigger Jenkins job in Go",
		Long:         desc,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			c.Job.Params, err = params.init()
			if err != nil {
				return
			}
			return triggerBuild(c)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&c.Jenkins.Url, "jenkins-url", c.Jenkins.Url, "URL of the Jenkins server")
	flags.StringVar(&c.Jenkins.User, "jenkins-user", c.Jenkins.User, "User for accessing Jenkins")
	flags.StringVar(&c.Jenkins.Pat, "jenkins-pat", c.Jenkins.Pat, "Personal access token (PAT) for accessing Jenkins")
	flags.BoolVarP(&c.Jenkins.Insecure, "insecure", "k", c.Jenkins.Insecure, "Allow insecure Jenkins server connections when using SSL")
	flags.StringVarP(&c.Job.Name, "job", "j", c.Job.Name, "The name of the Jenkins job to run")
	flags.StringVarP(&params.pString, "params", "p", params.pString, "The parameters of the job in key=value format, can specify multiple or separate parameters with commas, e.g., foo=bar,baz=qux")
	flags.StringVarP(&params.json, "params-json", "P", params.json, "The parameters of the job in JSON format, e.g., {\"foo\":\"bar\",\"baz\":\"qux\"}")
	flags.BoolVar(&c.Wait.Enabled, "wait", c.Wait.Enabled, "Wait for the job to complete, and return the results")
	flags.DurationVar(&c.Wait.PollTime, "poll-time", c.Wait.PollTime, "How often (duration) to poll the Jenkins server for results")
	flags.UintVar(&c.Wait.MaxAttempts, "max-attempts", c.Wait.MaxAttempts, "Max count of polling for results")

	cmd.MarkFlagRequired("job")

	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func triggerBuild(c config) error {
	fmt.Printf("Triggering Jenkins build for job: %+v, wait: %+v\n", c.Job, c.Wait)

	jenkins, err := c.Jenkins.createClient()
	if err != nil {
		return err
	}

	queueId, err := jenkins.BuildJob(context.Background(), c.Job.Name, c.Job.Params)
	if err != nil {
		return err
	}

	fmt.Printf("Job %s triggered successfully\nQueueID: %v\n", c.Job.Name, queueId)

	if !c.Wait.Enabled {
		return nil
	}

	var buildId int64
	// handle build queue
	for r := 0; r <= int(c.Wait.MaxAttempts); r++ {
		queueItem, err := jenkins.GetQueueItem(context.Background(), queueId)
		if err != nil {
			return err
		}
		// fmt.Printf("queueItem.raw: %+v\n", queueItem.Raw)
		why := queueItem.Raw.Why
		buildId = queueItem.Raw.Executable.Number

		// Notice: a new build will wait through a "quiet period" by default 5s.
		// deal with quiet period, get period time and sleep for a while.
		if strings.Contains(why, "In the quiet period.") {
			re := regexp.MustCompile(`\d+\.\d`)
			roundPeriod := re.FindString(why)
			roundPeriodFloat, err := strconv.ParseFloat(roundPeriod, 64)
			if err != nil {
				return err
			}
			waitDuration := 5 + int(roundPeriodFloat)
			fmt.Printf("Wait %v seconds for the quiet period.\n", waitDuration)
			time.Sleep((time.Duration(waitDuration)) * time.Second)
			continue
		}
		// when jenkins configuration have limited executor, if executor limit exceeded, wait for available executor.
		// If the new build is waiting for the executor, buildId is default 0;
		// if the new build got the executor, buildId would be set as the new one.
		if buildId == 0 {
			if r == int(c.Wait.MaxAttempts) {
				fmt.Printf("Max retry %v exceed. Start new build failed.\n", int(c.Wait.MaxAttempts))
				os.Exit(1)
			}
			fmt.Printf("New build in queue. Retry %d seconds later. Reason: %s.\n", int64(c.Wait.PollTime/time.Second), why)
			time.Sleep(c.Wait.PollTime)
		} else {
			fmt.Printf("New build %v started.\n", buildId)
			break
		}
	}

	// fmt.Printf("buildId: %v\n", buildId)
	return retry.Do(
		pollBuildResult(c, jenkins, buildId),
		retry.DelayType(retry.FixedDelay),
		retry.Delay(c.Wait.PollTime),
		retry.Attempts(c.Wait.MaxAttempts),
	)
}

func pollBuildResult(c config, jenkins *gojenkins.Jenkins, buildId int64) func() error {
	return func() error {
		fmt.Printf("\nPolling build result for job %s\n", c.Job.Name)

		build, err := jenkins.GetBuild(context.Background(), c.Job.Name, buildId)
		// fmt.Printf("build: %+v\n", build)

		if err != nil {
			return err
		}

		if build.IsRunning(context.Background()) {
			fmt.Printf("Job %s, build id %d is still running, retry after %s\n", c.Job.Name, build.GetBuildNumber(), c.Wait.PollTime)
			return &IsStillRunning{time.Now(), c.Job.Name, build.GetBuildNumber()}
		} else {
			if build.IsGood(context.Background()) {
				fmt.Printf("Job %s, build id %d , Result: %s\nURL: %s\n", c.Job.Name, build.GetBuildNumber(), build.Raw.Result, build.Raw.URL)
				return nil
			} else {
				return retry.Unrecoverable(fmt.Errorf("Job %s, build id %d , Result: %s\nURL: %s\n", c.Job.Name, build.GetBuildNumber(), build.Raw.Result, build.Raw.URL))
			}
		}
	}
}

// IsStillRunning indicate a Jenkins job is not done yet
type IsStillRunning struct {
	time        time.Time
	jobName     string
	buildNumber int64
}

func (r *IsStillRunning) Error() string {
	return fmt.Sprintf("job %s, build id %d is still running. (%s)\n", r.jobName, r.buildNumber, r.time.Format(time.Stamp))
}

type config struct {
	Jenkins jenkins
	Job     job
	Wait    wait
}

type wait struct {
	Enabled     bool
	PollTime    time.Duration
	MaxAttempts uint
}

type jenkins struct {
	Url      string
	User     string
	Pat      string
	Insecure bool
}

func (j *jenkins) createClient() (*gojenkins.Jenkins, error) {
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: j.Insecure},
	}}
	return gojenkins.CreateJenkins(client, j.Url, j.User, j.Pat).Init(context.Background())
}

type job struct {
	Name   string
	Params map[string][]string
}

type params struct {
	pString string
	json    string
}

func (p *params) init() (map[string][]string, error) {
	params := url.Values{}

	if p.json != "" {
		fmt.Printf("p.json: %v\n", p.json)
		if err := json.Unmarshal([]byte(p.json), &params); err != nil {
			return nil, err
		}
	}
	fmt.Printf("p.string: %v\n", p.pString)
	pList := strings.Split(p.pString, ",")
	for _, v := range pList {
		p := strings.Split(v, "=")
		name := p[0]
		value := p[1]
		params.Add(name, value)
	}

	return params, nil
}
