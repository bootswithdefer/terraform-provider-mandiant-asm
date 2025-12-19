#!groovy
pipeline {
  agent {
    label 'ec2-docker'
  }
  options {
    buildDiscarder(logRotator(numToKeepStr: '20'))
  }
  triggers {
    cron('H H * * *') //run once per day
  }
  stages {
    stage('placeholder') {
      steps {
        script {
          echo "Hello world"
        }
      }
    }
  }
  post {
    always {
      clean()
    }
  }
}
