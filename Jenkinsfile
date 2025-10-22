pipeline {
    agent any
    
    environment {
        DOCKER_REGISTRY = "docker.io"
        PROJECT_NAME = "product-update-service"
        KUBE_NAMESPACE = "default"
    }
    
    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }
        
        stage('Docker Login') {
            steps {
                script {
                    withCredentials([usernamePassword(
                        credentialsId: 'docker-hub-credentials',
                        usernameVariable: 'DOCKER_USERNAME',
                        passwordVariable: 'DOCKER_PASSWORD'
                    )]) {
                        sh "docker login -u $DOCKER_USERNAME -p $DOCKER_PASSWORD $DOCKER_REGISTRY"
                    }
                }
            }
        }
        
        stage('Build Docker Image') {
            steps {
                script {
                    // Get first 5 characters of commit hash
                    COMMIT_SHORT = sh(script: 'git rev-parse --short=5 HEAD', returnStdout: true).trim()
                    IMAGE_TAG = "v${BUILD_NUMBER}"
                    FULL_IMAGE_TAG = "${DOCKER_REGISTRY}/${PROJECT_NAME}:${IMAGE_TAG}"
                    COMMIT_IMAGE_TAG = "${DOCKER_REGISTRY}/${PROJECT_NAME}:${COMMIT_SHORT}"
                    
                    echo "Building image: $FULL_IMAGE_TAG"
                    echo "Commit tag: $COMMIT_IMAGE_TAG"
                    
                    sh "docker build -t $FULL_IMAGE_TAG -t $COMMIT_IMAGE_TAG ."
                }
            }
        }
        
        stage('Push Docker Image') {
            steps {
                script {
                    sh "docker push $FULL_IMAGE_TAG"
                    sh "docker push $COMMIT_IMAGE_TAG"
                }
            }
        }
        
        stage('Update Kubernetes Deployment') {
            steps {
                script {
                    withCredentials([file(
                        credentialsId: 'kubeconfig',
                        variable: 'KUBECONFIG'
                    )]) {
                        sh """
                            kubectl set image deployment/product-update-service \
                            app=$FULL_IMAGE_TAG \
                            -n $KUBE_NAMESPACE
                            
                            kubectl rollout status deployment/product-update-service -n $KUBE_NAMESPACE --timeout=300s
                        """
                    }
                }
            }
        }
    }
    
    post {
        always {
            sh 'docker logout $DOCKER_REGISTRY'
            cleanWs()
        }
        success {
            echo "Deployment successful! Image: $FULL_IMAGE_TAG"
        }
        failure {
            echo "Deployment failed!"
        }
    }
}