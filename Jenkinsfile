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
                stage('Analysis and security') {
                    agent { label 'raspberry-pi' }
                    steps {
                        checkout scm
                        sh 'bash ci/jenkins/analyze.sh'
                    }
                    post {
                        always {
                            archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true
                        }
                    }
                }

                stage('Linux build') {
                    agent { label 'raspberry-pi' }
                    steps {
                        checkout scm
                        sh 'bash ci/jenkins/build-linux.sh'
                    }
                    post {
                        always {
                            archiveArtifacts artifacts: 'dist/**', allowEmptyArchive: true, fingerprint: true
                        }
                    }
                }

                stage('macOS build') {
                    agent { label 'mac-build' }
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
