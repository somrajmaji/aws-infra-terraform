variable aws_region {
    default = "ap-south-1"
}

variable vpc_cidr {
    default = "10.0.0.0/16"
}

variable public_subnet {
    default = "10.0.1.0/24"
}

variable my-ip {
    default = "49.37.9.67/32"
}

variable instance_type {
    default = "t3.micro"
}

variable "key_name" {
  description = "cli-key.pem"
  type = string 
  default = "cli-key.pem"
}