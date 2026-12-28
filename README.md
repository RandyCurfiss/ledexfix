This is a program to read LEDES 1998B files.
LEDES 1998B is a format law firms use for electronic billing.

It's very similar to a CSV, but it is separated by pipes.
The format is rigid. There have to be the same number of pipes in each line.

I worked at a company that accepted these invoices and put them through a database.
So this program will check the number of pipes on each line.
It will also check for any extra characters (non-ASCII), like “, ’, etc.