pipeline {
    agent any

    environment {
        APP_NAME    = "myapp"
        EC2_USER    = credentials('ec2-user')
        EC2_HOST    = credentials('ec2-host')
        DEPLOY_PATH = "/home/ubuntu/Applications/myapp"
    }

    stages {

        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Build') {
            steps {
                sh '''
                    export PATH=$PATH:/usr/local/go/bin
                    GOOS=linux GOARCH=amd64 go build -o myapp .
                '''
            }
        }

        stage('Test') {
            steps {
                sh '''
                    export PATH=$PATH:/usr/local/go/bin
                    go test ./...
                '''
            }
        }

        stage('Deploy') {
            when {
                branch 'main'
            }
            steps {
                sshagent(['ec2-ssh-key']) {
                    sh '''
                        ssh -o StrictHostKeyChecking=no ${EC2_USER}@${EC2_HOST} \
                            "mkdir -p ${DEPLOY_PATH} && sudo systemctl stop myapp || true && rm -f ${DEPLOY_PATH}/myapp"

                        scp -o StrictHostKeyChecking=no myapp ${EC2_USER}@${EC2_HOST}:${DEPLOY_PATH}/myapp

                        ssh -o StrictHostKeyChecking=no ${EC2_USER}@${EC2_HOST} \
                            "sudo systemctl start myapp"
                    '''
                }
            }
        }
    }

    post {
        success {
            echo 'Deployment successful!'
        }
        failure {
            echo 'Pipeline failed!'
        }
    }
}
