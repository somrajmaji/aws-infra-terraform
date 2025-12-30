output "ec2_public_ip" {
  value = aws_instance.tterraform-cli-ec2.public_ip
}

output "s3_bucket_name" {
  value = aws_s3_bucket.terraform-cli-s3-bucket.bucket
}
