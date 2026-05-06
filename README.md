# Gator installation and use:
Hi there! if you are reading this, then you are downloading and installing Gator!
For this program, you must have both postgres and go installed to your computer.
To install gator, you must use the CLI command go install go install github.com/lucasshanewalsh2013-del/Gator
Create a `.gatorconfig.json` file in your home directory. here is the structure for the file:
```json
{
  "db_url": "postgres://username:password@localhost:5432/database?sslmode=disable",
  "current_user_name": "yourname"
}
```
And then run the program using gator (command name).
here are some commands you can run!
1. login - this command will log an existing user in
2. register - this is how you add a new user to gator
3. reset - this is purely for testing purposes and resets your ENTIRE database. No users, no feeds
4. users - this shows all current registered users
5. agg - this command aggregates all the feeds
6. addfeed - adds a feed to your database
7. feeds - shows all current feeds
8. follow - follows a feed
9. unfollow - unfollows a feed
10. following - shows all feeds the current user is following
11. browse - lets current user view their latest posts (with an optional "limit" paramater)
examples:
```bash
gator register Bob
gator login Bob
gator agg 30s
gator browse 10
```