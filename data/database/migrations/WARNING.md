# Warning
in case of moving services as isolated microservices 
which have ownership of part of these tables that mentioned in this package
you need to have separate migrations package for each repository such as 
access_control/migrations that only keep access_control and permissions migrations
user/migrations...