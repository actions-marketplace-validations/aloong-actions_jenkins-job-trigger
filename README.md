# Jenkins Job Trigger Action

[![CI](https://github.com/aloong-actions/jenkins-job-trigger/actions/workflows/cicd.yml/badge.svg)](https://github.com/aloong-actions/jenkins-job-trigger/actions/workflows/cicd.yml)

A GitHub Action for triggering Jenkins jobs remotely. This action allows you to seamlessly integrate Jenkins jobs into your GitHub Actions workflows.

## Features

- 🔄 Trigger Jenkins jobs from GitHub Actions
- 🔑 Secure authentication with Jenkins
- 📊 Support for job parameters
- 🚀 Wait for job completion option
- 📝 Detailed job status reporting

## Usage

```yaml
name: Trigger Jenkins Job
on: [push]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Trigger Jenkins Job
        uses: aloong-actions/jenkins-job-trigger@v1
        with:
          jenkins-url: ${{ secrets.JENKINS_URL }}
          jenkins-user: ${{ secrets.JENKINS_USER }}
          jenkins-token: ${{ secrets.JENKINS_TOKEN }}
          job-name: 'my-jenkins-job'
          parameters: |
            param1=value1
            param2=value2
          wait-for-completion: 'true'
```

## Inputs

| Name | Required | Description |
|------|----------|-------------|
| jenkins-url | Yes | Jenkins server URL |
| jenkins-user | Yes | Jenkins username |
| jenkins-token | Yes | Jenkins API token |
| job-name | Yes | Name of the Jenkins job to trigger |
| parameters | No | Job parameters in key=value format |
| wait-for-completion | No | Wait for job completion (default: false) |

## License

This project is licensed under the MIT License - see the LICENSE file for details.
