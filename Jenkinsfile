pipeline {
    agent none
    options {
        timestamps()
        timeout(time: 60, unit: 'MINUTES')
        buildDiscarder(logRotator(numToKeepStr: '30'))
        disableConcurrentBuilds(abortPrevious: true)
    }
    stages {
        stage('Pull request quality') {
            parallel {
                stage('Linux quality and build') {
                    agent { label 'build && linux' }
                    tools { go 'Go 1.25.0' }
                    environment { GOTOOLCHAIN = 'local' }
                    steps {
                        checkout scm
                        sh 'go install github.com/zricethezav/gitleaks/v8@v8.24.3'
                        sh 'go install golang.org/x/vuln/cmd/govulncheck@v1.2.0'
                        sh 'bash ci/jenkins/analyze.sh && bash ci/jenkins/build-linux.sh'
                    }
                    post { always { archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true } }
                }
                stage('macOS build') {
                    agent { label 'mac-build && unix' }
                    tools { go 'Go 1.25.0' }
                    environment { GOTOOLCHAIN = 'local' }
                    steps {
                        checkout scm
                        sh 'bash ci/jenkins/build-macos.sh'
                    }
                    post { always { archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true } }
                }
                stage('Windows DLL and ABI') {
                    agent { label 'windows' }
                    tools { go 'Go 1.25.0' }
                    environment {
                        GOTOOLCHAIN = 'local'
                        CGO_ENABLED = '1'
                    }
                    steps {
                        checkout scm
                        bat 'go test ./...'
                        bat 'call ci\\jenkins\\build-windows.bat'
                    }
                    post { always { archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true } }
                }
            }
        }
    }
    post {
        success { echo 'All configured analysis and platform build stages passed.' }
        failure { echo 'CI failed. Review the failed stage logs before merging.' }
        aborted { echo 'CI was aborted or superseded by a newer build.' }
    }
}
