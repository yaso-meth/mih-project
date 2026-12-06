<h1>The MIH Personal Intelligence Divice</h1>
Open source stack used to create your own personal intelligence divece. When you set up your MIH DIP used as an anything machine.

It enable you to create a machine that actually works for you with access to your own 
<ul>
  <li>personal intelligence agent</li>
  <li>personal authentications</li>
  <li>personal api hub</li>
  <li>personal mih package hub</li>
  <li>personal Git repository</li>
  <li>personal storage</li>
  <li>personal proxy</li>
  <li>personal S3 storage</li>
  <li></li>

set up useing docker image.
</ul>
<h2>Prerequisite:-</h2>
<ol>
  <li>Tested with Ubuntu Server OS installed (24.04 tested)</li>
  <li>Docker is Installed.</li>
  <li>Git is Installed.</li>
  <li>Sudo permission granted.</li>
</ol>
<h2>Get Started:-</h2>
<ol>
  <li>Clone Git Repo.</li>
  <li>Navigate to mih-project directory. <pre><code>cd mih-stack</code></pre></li>
  <li>Create .env file in the same location as docker-compose.yml<pre><code>
SQL_ROOT_PW=*PASSWORD*
SQL_USER=*USER*
SQL_USER_PW=*PASSWORD*

SUPERTOKENS_DB=supertokens
SUPERTOKENS_API_KEY=*API KEY*

MINIO_ROOT_USER=*USER*
MINIO_ROOT_PW=*PASSWORD*

CERTBOT_EMAIL=*ADMIN_EMAIL*
CERTBOT_APP_DOMAIN=*APP_DOMAIN*
CERTBOT_API_DOMAIN=*API_DOMAIN*
CERTBOT_STORAGE_DOMAIN=*STORAGE_DOMAIN*
CERTBOT_MONITOR_DOMAIN=*MONITOR_DOMAIN*
CERTBOT_AI_DOMAIN=*AI_DOMAIN*

GITEA_SQL_ROOT_PW=*GITEA_SQL_ROOT_PW*
GITEA_SQL_USER=*GITEA_SQL_USER*
GITEA_SQL_PW=*GITEA_SQL_PW*
GITEA_SQL_DB=*GITEA_SQL_DB*

WP_SQL_DB=*WP_SQL_DB*
WP_SQL_ROOT_PW=*WP_SQL_ROOT_PW*
WP_SQL_USER=*WP_SQL_USER*
WP_SQL_USER_PW=*WP_SQL_USER_PW*
</code></pre></li>
  <li>Configure MIH-AI.</li>
  <ol>
    <li>If your server hardware has an Nvidia GPU, follow the instructions below "How to enable MIH-AI GPU usage"</li>
    <li>If your server hardware does not use an Nvidia GPU, continue with the next step.</li>
  </ol>
  <li>Start MIH Server.</li>
  <pre><code>sudo docker compose up -d --build</code></pre>
  <li>Check the status of the new MIH server using Portainer. <code>https://localhost:9443/</code> (Change Local Host to IP if necessary).</li>
  <ol>
    <li>If all containers are running without errors, proceed to step 7<br></li>
    <li>If MIH-Minio did not start correctly, run <code>sudo chown 1001 File_Storage/</code> in the project directory, stop MIH Server (see details below), then start MIH Server again. <pre><code>sudo chown 1001 File_Storage</code></pre></li>
  </ol>
  <li>Set Up MIH-Minio config</li>
  <ol>
    <li>Access MIH-Minio using <code>https://localhost:9001/login</code> (Change Localhost to IP if necessary).</li>
    <li>Add/ Generate access key to MIH-Minio.</li>
    <li>Create a bucket called mih-stack.</li>
    <li>Non-Prod: make the mih bucket public.</li>
    <li>Prod: keep the mih bucket private.</li>
  </ol>
  
</ol>

<h2>How to Stop MIH Server:-</h2>
<pre><code>sudo docker compose down</code></pre>

<h2>How to enable MIH-AI GPU:-</h2>
<ol>
   <li> Uncomment the code block in MIH-AI docker-compose.yaml
     <pre><code>
# deploy:<br>
#   resources:<br>
#     reservations:<br>
#       devices:<br>
#         - driver: nvidia<br>
#           count: all # or specify a number of GPUs<br>
#           capabilities: [gpu]
     </code></pre></li>
</ol>
