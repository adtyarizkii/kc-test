# klikcair-test
This Backend App / Web Service API is using Golang.

## Installation

Use the package manager [golang](https://go.dev/) to install application.
```
go install
```

## Usage
First, create database with name `kc-test` in MySQL
```bash
CREATE DATABASE kc-test;
```
Then, run project with :
```bash
go run main.go
```
You can test the application with these routes first :
- Register :
```
METHOD : POST
{{baseUrl}}/api/v1/register

# These route need raw json request body:
{
    "name":"Your Name",
    "email":"Your email",
    "password":"Your Password"
    "balance":50000
}
```
NOTE : YOU CAN'T SIGN UP IF EMAIL HAS ALREADY BEEN REGISTERED / TAKEN. AND MINIMUM BALANCE MUST 50000.

- Login:
```
METHOD : POST
{{baseUrl}}/api/v1/login

# These route need raw json request body:
{
    "email": "Your registered email",
    "password": "Your registered password"
}
```
NOTE : YOU CAN'T SIGN IN IF YOU NOT SIGN UP YET OR THE PASSWORD IS WRONG.

## Two requirements APIs from KlikCair (Withdraw API & Balance Inquiry API)

- Get User Balance :
```
METHOD : GET
{{baseUrl}}/api/v1/user/balance
```
NOTE : YOU HAVE TO LOGIN FIRST AND INSERT THE TOKEN FOR USING THIS ENDPOINT.

- Withdrawal : 
```
METHOD : POST
{{baseUrl}}/api/v1/transaction/withdraw

# These route need raw json request body. For Example:
{
    "amount": 60000
}
```
NOTE : YOU HAVE TO LOGIN FIRST AND INSERT THE TOKEN FOR USING THIS ENDPOINT.

## This app not only contains two endpoints (withdrawals and balance information), but also have many other API endpoints, such as for transfers, cash deposits, and more. For more information, please refer to the API documentation provided at `kc-test.postman_collection.json` using Postman.