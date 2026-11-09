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
                    agent { label 'build && unix' }
                    steps {
                        checkout scm
                        sh 'bash ci/jenkins/run-in-container.sh bash -c "bash ci/jenkins/analyze.sh && bash ci/jenkins/build-linux.sh"'
                    }
                    post {
                        always {
                            archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true
                        }
                    }
                }

                stage('macOS build') {
                    agent { label 'mac-build && unix' }
                    steps {
                        checkout scm
                        sh 'bash ci/jenkins/build-macos.sh'
                    }
                    post {
                        always {
                            archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true
                        }
                    }
                }
            }
        }
    }

    post {
        success {
            echo 'All configured analysis and platform build stages passed.'
        }
        failure {
            echo 'CI failed. Review the failed stage logs before merging.'
        }
        aborted {
            echo 'CI was aborted or superseded by a newer build.'
        }
    }
}
