# Websites

**English** · [Español](../es/websites.md) · [Català](../ca/websites.md)

Everything about hosting a website: creating it, installing an application,
changing its PHP settings, deploying it from Git and reaching its files over SFTP.

## Creating a website

**Websites & Domains → Add website.** Enter the host name (point its DNS A/AAAA
record at the server first, so the HTTPS certificate can be issued), choose
who owns it and how it runs:

| Runtime | For |
|---|---|
| Static | HTML, CSS and JavaScript files, no server code |
| PHP 7.4 – 8.4 | WordPress, Joomla, Drupal, Laravel and any PHP code |
| Node.js, Python, Go | Your own application: give its start command; it listens on `$PORT` |

Each website runs in its own container, as its own system user, with its own
memory and CPU limits (only administrators change those). Its files live in
`/var/lib/openplex/sites/<name>/`; the web server serves the **document
root**, `public/` by default.

Subdomains (`blog.example.com`) are websites of their own. **Aliases** are extra
names that show the same website (`www.example.com`).

### HTTPS certificate

The edge gets a free certificate for each name (Let's Encrypt, with ZeroSSL as a
fallback) and renews it on its own. The website's **Overview** shows each
name's certificate: **valid until** a date, **being requested** (usually under
a minute), **not issued** (still none 30 minutes after the name was added) or
**expires** on a date **and has not renewed yet**. Not issued or not renewed almost always
means the name's DNS does not point at the server, an AAAA record points at an
IPv6 address that does not work, or port 80 is blocked; administrators get an
[alert](installation.md#e-mail-alerts) too. Behind Cloudflare, use the
**Full (strict)** SSL mode: Cloudflare answers 525 while the server has no
certificate. Keep Cloudflare's **Always Use HTTPS** off: the certificate is
issued through the proxy over plain HTTP, and with that setting Cloudflare
redirects the request to HTTPS before it reaches the server (OpenPlex already
redirects visitors to HTTPS).

### Page not found (404)

On a static website, a page that doesn't exist shows the website's own
`404.html`, from the top of its document root, with the 404 status. Without
that file the answer is an empty 404, as before. PHP and other websites
answer missing pages themselves (WordPress, Joomla and Drupal show their own
page).

### Response headers

**Settings → Response headers** (administrators only) adds HTTP headers to
every answer of the website and its aliases, whatever it runs: for example
`Content-Security-Policy`, `Strict-Transport-Security`, `X-Frame-Options` or
`Permissions-Policy`. They replace a header of the same name that the website
itself sends. **Add recommended** fills in the usual security headers
(`Strict-Transport-Security: max-age=31536000`, `X-Frame-Options: SAMEORIGIN`
and a `Permissions-Policy` without camera, microphone or location); change or
remove any before saving. `X-Content-Type-Options: nosniff` and
`Referrer-Policy: strict-origin-when-cross-origin` are already sent for every
website.

A website can have up to 30 headers. Names use letters, digits and `-`;
values can't contain quotes, backslashes, braces or line breaks. Headers the
web server manages (`Content-Length`, `Content-Encoding`, `Server`…) can't
be set. Saving applies them within seconds, without restarting the website.

## Applications: WordPress, Joomla, Drupal

When you create a website, choose an **Application**. You can also install one
later on an empty website, from **Application → Install an application** on its
overview.

1. Give the site title, the administrator's username and e-mail, and the
   administrator password (one is generated: copy it, OpenPlex does not keep
   it). WordPress and Drupal can be installed in English, Spanish or Catalan;
   Joomla in English (add languages from its administration).
2. OpenPlex switches the website to PHP, in a version the application supports
   (Joomla 6 and Drupal 11 need PHP 8.3 or later), and creates a MariaDB
   database for it, which counts towards the owner's database quota.
3. The latest release is downloaded from the project itself and installed in
   the document root. It takes one or two minutes; the **Application** card
   shows the progress, then the version, the database and a link to the
   administration.

The document root must be empty: the installer never overwrites files. If an
install fails, it removes the files it wrote and its database, and the card
says why; you can try again. Only the owner of the website (and the people who
manage that account) can install applications, because the database is
created in the owner's name.

WordPress may start in English for a few days after a new release, until the
translation is published; it then offers it under **Dashboard → Updates**.

### Updating an application

The **Application** card lists what can be updated: the application itself
and, for WordPress, its plugins and themes, for Drupal its modules. OpenPlex
checks once a day; **Check now** checks straight away. **Update** lets you
choose what to update and then:

1. backs up the website's files and the application's database (it appears in
   **Backups** marked *before an update*); if the backup fails, nothing is
   updated;
2. updates with the application's own tools: WP-CLI for WordPress (with the
   database upgrade and the translations), Joomla's command line for Joomla,
   Composer and Drush for Drupal (Drush is added to the project the first
   time; the website is in maintenance mode meanwhile, and a failed Composer
   run puts the previous code back);
3. checks that the website still answers. If it shows a server error, the
   card says the update failed: restore the backup from the website's
   **Backups** tab.

Notes:

- Joomla extensions are updated from Joomla's administration (**System →
  Update → Extensions**); the card lists them.
- Drupal is updated within the versions its `composer.json` allows: a new
  major version, or a module pinned to an exact version, is not offered.
- An update needs the website running and Internet access from the server; it
  usually takes under a minute (a few minutes for Drupal).
- Only the owner of the website (and the people who manage that account) can
  check and update, as with installs. You can still update from the
  application's own administration.

### Security checks

The **Security** part of the **Application** card lists what weakens the
website, checked with the updates (daily or with **Check now**):

| Application | Checks (✓ = OpenPlex can fix it) |
|---|---|
| WordPress | theme and plugin editor on ✓, debug mode on ✓, XML-RPC on ✓, `wp-config.php` readable by other users ✓, an administrator called `admin`, inactive plugins |
| Joomla | debug mode on ✓, PHP errors shown ✓, HTTPS not forced (when the website has HTTPS) ✓, `installation` folder left ✓, `configuration.php` readable by other users ✓, a user called `admin` |
| Drupal | packages with known vulnerabilities (`composer audit`), trusted host names not set ✓, `update.php` open to anyone ✓, PHP errors shown ✓, `settings.php` writable ✓, the main administrator called `admin` |
| Every website | HTTPS not forced, a PHP version without security fixes (7.4, 8.0, 8.1), PHP errors shown on the pages |

Tick the problems to fix and press **Fix the selected problems**. The fixes
are the usual ones: `DISALLOW_FILE_EDIT` and `WP_DEBUG` in `wp-config.php`, a
small must-use plugin that answers XML-RPC with 403 (delete
`wp-content/mu-plugins/openplex-disable-xmlrpc.php` to turn it back on),
Joomla's global configuration, lines marked `// OpenPlex security` at the
end of Drupal's `settings.php` (trusted host names are the website's name and
its aliases), and private or read-only permissions. If the website stops
answering afterwards, the configuration file is put back as it was. The
others (an `admin` account, the website's own settings) are yours to change.

New installs no longer suggest `admin` as the administrator's name.

### Staging copies

A staging copy is a separate copy of a website, on a subdomain, to try
updates, plugins or changes before visitors see them.

**Create a staging copy** (on the **Application** card) makes the website
`staging.<your site>` (or another name you choose) with the same runtime, PHP
version and PHP settings, a new database, and a copy of the files and the
database of the live website. The copy is then adapted: its configuration
points at its own database, WordPress addresses are rewritten, and WordPress
and Joomla ask search engines not to index it. The live website is not
changed.

The staging name must point to the server, as the live website does (it does
when the panel manages your DNS), for the copy to be reachable and get its
HTTPS certificate. It counts as a website and a database of the account.

On the copy, **Push to `<live site>`** copies it back over the live website.
Choose:

- **Files**: code, plugins, themes and uploads. The live configuration file
  (`wp-config.php`, `configuration.php` or `sites/default/settings.php`) is
  kept, so the live website keeps its own database.
- **Database**: content and settings. Whatever changed on the live website
  since the copy was made (comments, orders, new users…) is lost.

Before pushing, OpenPlex backs up the live website and its database (marked
*before a staging push* in **Backups**); if that fails, nothing is changed.
After pushing, WordPress gets its addresses and its search engine setting
back, Drupal's caches are rebuilt, and OpenPlex checks the live website still
answers; if it does not, restore that backup.

To get a fresh copy, delete the staging website and create a new copy. Its
database stays until you delete it under **Databases** (deleting the live
website also deletes its subdomains, staging copies included).

## PHP settings

On a PHP website, **Settings → PHP settings** changes these values. Empty
fields keep the default (shown in grey).

| Setting | Default | Limits |
|---|---|---|
| Memory per script (`memory_limit`) | 256M | 32M up to the website's memory |
| Largest file upload (`upload_max_filesize`) | 64M | up to 2048M |
| Largest form submission (`post_max_size`) | 64M | up to 2048M, at least the upload size |
| Script time limit (`max_execution_time`) | 60 s | 1 – 3600 |
| Time to read a request (`max_input_time`) | 60 s | 1 – 3600 |
| Form fields per request (`max_input_vars`) | 3000 | 100 – 100000 |
| Session lifetime (`session.gc_maxlifetime`) | 1440 s | 60 – 604800 |
| Show errors on the pages (`display_errors`) | Off | On / Off |
| Open remote URLs as files (`allow_url_fopen`) | On | On / Off |
| Time zone (`date.timezone`) | UTC | e.g. `Europe/Madrid` |
| Disabled functions (`disable_functions`) | none | comma-separated names |

Saving restarts the website's container (a few seconds). The values apply to
the website, its scheduled tasks and its web terminal alike. Keep
**Show errors** off on a live site: error messages can reveal paths and
settings to visitors.

## Deploying from Git

The **Git** tab of a website deploys a branch of a repository into it, by
hand or on every push.

1. Enter the **repository address**: SSH (`git@github.com:owner/repo.git`,
   `ssh://git@host:port/path`) for private repositories, or HTTPS for public
   ones (no password or token in the address). Then the **branch**, and the
   **folder** inside the website's directory where the code goes: the
   document root (`public`) for a site whose repository is the site itself,
   or empty (the website's directory) for a framework whose repository has a
   `public` folder of its own, such as Laravel.
2. **Set up Git deploy** creates a deploy key for this website. Add it to the
   repository as a read-only deploy key (GitHub: *Settings → Deploy keys*;
   GitLab: *Settings → Repository → Deploy keys*).
3. **Deploy now**. To deploy on every push, add the **webhook address** to
   the repository as a push webhook (content type `application/json`) and
   keep **Deploy on every push** on. Pushes to other branches are ignored.

Each deploy fetches the latest commit of the branch and makes the folder's
tracked files match it. Files the repository does not track (uploads,
caches, `.env`) are kept. Then:

- the **build command**, if any, runs in the folder: inside the website's
  own container for PHP, Node.js, Python and Go (`composer install
  --no-dev`, `npm ci && npm run build`…), in a shell with git and common
  tools for static websites;
- Node.js, Python and Go applications are restarted.

The tab shows the deployed commit, who started it (by hand or the webhook)
and the output of the last deploy. A push while a deploy runs starts one
more deploy when it ends. The webhook address is a secret: **Change the
address** if it leaks. Fetching runs as the website's user in a throwaway
container that sees only the website's files; SSH host keys are accepted the
first time and checked afterwards. Removing Git deploy leaves the files.

## File manager

The website's **Files** tab is a file manager in the browser:

- **Upload** files or a whole folder (its subfolders are kept), or drop
  files and folders from your computer onto the list, or onto a folder to
  upload into it.
- **Move** files by dragging them onto a folder, onto the `..` row (the
  parent folder) or onto a folder of the path at the top; tick several to move
  them together. **Move to…** does the same by typing the folder, which is
  created when missing. A file is never replaced: moving onto an existing name
  is refused.
- **Right-click** a file or folder for its actions: open or edit, download,
  extract a `.zip`, `.tar.gz` or `.tar` here or into a folder, compress,
  rename, move, permissions and delete. With several ticked, the menu acts on
  all of them. Right-click an empty area to create a folder or a file, or to
  upload.
- Text files open in an editor with syntax highlighting (**Ctrl+S** saves).

Everything stays inside the website's folder and belongs to the website's
user, as with SFTP.

## Files over SFTP

Besides the file manager (**Files** tab), every user can reach their websites'
files with an SFTP client such as FileZilla, WinSCP or Cyberduck. The details
are under **API & SSH keys → SFTP access**:

| | |
|---|---|
| Host | the panel's address (or the server's) |
| Port | 2222 |
| Username | your panel username |
| Password | an **SFTP password** set on that page, or one of your **SSH keys** |

The SFTP password is separate from the panel password, and cannot be the same:
SFTP clients store it, and it never opens the panel. With an SSH key, add its
public part under **SSH keys** on the same page.

After signing in you see one folder per website whose files you can manage:
your own websites, those of the accounts you manage, and websites shared with
you with the **Files** area (read-only if the share is). New files belong to
the website's user, as with the file manager. Links, moving files between
websites and running commands are not available.

On the first connection the client shows the server's key fingerprint:
compare it with the one on the **SFTP access** card. Repeated failed sign-ins
from an address ban it (Fail2Ban), like failed panel logins.

The server listens on port 2222 (`OPENPLEX_SFTP_LISTEN`, see
[installation](installation.md#configuration)); the panel's firewall keeps it
open. On a server that uses ufw instead, the installer opens it; if ufw still
blocks it (for example after updating from the panel), the **SFTP access**
card says so, and an administrator runs `ufw allow 2222/tcp` on the server.

### SFTP accounts of a website

To give someone access to one website only — a developer, a designer — without
a panel account, add an **SFTP account** in the website's **Files** tab. It
signs in to the same server and port as `name@website` (for example
`dev@example.com`) with its own password, its own SSH key or both, and cannot
open the panel.

- **Folder**: the whole website, or one of its folders (for example
  `public/wp-content/uploads`); the account sees nothing above it.
- **Read-only**: it can download but not change anything.
- **End date**: from then on it cannot sign in. You can also turn an account
  off and on, or delete it; that ends its access within seconds, even in an
  open session.

Accounts stop working while the website or its owner is suspended, and are
deleted with the website. Only the website's owner (and whoever manages that
account) can manage them; people the website is shared with cannot. A website
can have up to 20. Sign-ins and changes appear in the audit log.
