# Jenkins Job Trigger Action

[![CI](https://github.com/aloong-actions/jenkins-job-trigger/actions/workflows/cicd.yml/badge.svg)](https://github.com/aloong-actions/jenkins-job-trigger/actions/workflows/cicd.yml)

GitHub Action to trigger Jenkins job and wait for the result, written in Go

Original github action(have bug): [jenkins-job-trigger](https://github.com/marketplace/actions/jenkins-job-trigger-in-go)

## Usage

### Prepare your Jenkins Personal Access Token (PAT)

Check out [How to get the API Token for Jenkins](https://stackoverflow.com/questions/45466090/how-to-get-the-api-token-for-jenkins)

### Input Variables

| Name | Description |
|---|---|
| jenkins-url | URL of Jenkins server. e.g., http://myjenkins.com:8080. |
| jenkins-user | User name of Jenkins. |
| jenkins-pat | Personal access token (PAT) for accessing Jenkins. |
| insecure | true/false. Allow insecure Jenkins server connections when using SSL (default false). |
| job | The name of the Jenkins job to run. <br/>If the joburl is `https://<host>/job/TMCAS/job/TEST/job/test-jenkins-trigger/`, then the job name should be `TMCAS/job/TEST/job/test-jenkins-trigger` |
| params | Optional, The parameters of the job in key=value format, can specify multiple or separate parameters with commas, e.g., foo=bar,baz=qux. <br/>If your job params are all default values, just set the value in your workflow as `''` |
| params-json | Optional, The parameters of the job in JSON format, e.g., {"foo":"bar","baz":"qux"}. <br/>If your job params are all default values, just set the value in your workflow as `'{}'` |
| wait | true/false. Wait for the job to complete, and return the results (default true). |
| poll-time | How often (duration) to poll the Jenkins server for results (default 10s) |
| max-attempts | Max count of polling for results (default 60)<br/>The total retry time is 600s(10min) |

> :warning:**Note**:
> If you use organization level secrets, and your repository is `PUBLIC`, make sure the org level secrets's `Repository access` property is set to `All repositories`, otherwise the action could not read the secrets.

### Example

#### job without params:
```yaml
jobs:
  trigger-jenkins:
    runs-on: ubuntu-latest
    steps:
      - id: trigger jenkins job
        uses: aloong-actions/jenkins-job-trigger@v1
        with:
          jenkins-url: 'https://your-jenkins.com'
          jenkins-user: ${{ secrets.JENKINS_USER }}
          jenkins-pat: ${{ secrets.JENKINS_PAT }}
          job: 'MY-PROJECT/job/SUB-FOLDER/job/MY-JOB'
          params-json: '{}'
```
:warning:**Note**: only use `params-json` when your job doesn't need any parameters due to known issues.

#### job with params:
```yaml
jobs:
  trigger-jenkins:
    runs-on: ubuntu-latest
    steps:
      - id: trigger jenkins job
        uses: aloong-actions/jenkins-job-trigger@v1
        with:
          jenkins-url: 'https://your-jenkins.com'
          jenkins-user: ${{ secrets.JENKINS_USER }}
          jenkins-pat: ${{ secrets.JENKINS_PAT }}
          job: 'MY-PROJECT/job/SUB-FOLDER/job/MY-JOB'
          params: "build_id=${GITHUB_RUN_NUMBER},param1=value1,param2=value2"
```

#### the job is parameterized, and one parameter value is array:

job params sample:
```
params:
  build_id: int
  param: [foo,bar]
```

job config sample:
```yaml
jobs:
  trigger-jenkins:
    runs-on: ubuntu-latest
    steps:
      - id: trigger jenkins job
        uses: aloong-actions/jenkins-job-trigger@v1
        with:
          jenkins-url: 'https://your-jenkins.com'
          jenkins-user: ${{ secrets.JENKINS_USER }}
          jenkins-pat: ${{ secrets.JENKINS_PAT }}
          job: 'MY-PROJECT/job/SUB-FOLDER/job/MY-JOB'
          # MY-JOB's parameter param1's value is array: [foo,bar]
          params: "build_id=${GITHUB_RUN_NUMBER},param1=foo,param1=bar"
```
:warning:**Note**: Don't add spaces between params, the action would truncate the commands.


> See also: [Access context information in workflows and actions](https://docs.github.com/en/actions/learn-github-actions/contexts)