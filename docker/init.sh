#!/bin/bash

BUCKET_NAME="bucket-name"

AWS_ACCESS_KEY_ID=access_key
AWS_SECRET_ACCESS_KEY=secret_key

awslocal s3api create-bucket --bucket $BUCKET_NAME

echo "bucket '$BUCKET_NAME' created successfully"
