# Setting up your plugin configuration for oAuth

  - Go to the Mattermost Azure DevOps plugin configuration page on Mattermost as **System Console > Plugins > Mattermost Azure Devops plugin**.
  - On the Mattermost Azure DevOps plugin configuration page, you need to configure the following:
    - **Azure Devops API base URL**: Enter the base URL for Azure DevOps API (`https://dev.azure.com`).
    - **Azure Devops OAuth App ID**: The App ID of your created application on [AzureDevops](https://app.vsaex.visualstudio.com).
    - **Azure Devops OAuth Client Secret**: The client secret of your created application on [AzureDevops](https://app.vsaex.visualstudio.com).
    - **Encryption Secret**: Regenerate a new encryption secret.

      ![image](https://user-images.githubusercontent.com/100013900/181712756-c235fad3-e978-45c3-894a-5834832b872a.png)

**Note on Personal Access Token (PAT) authentication:** PAT authentication does not require any additional plugin-wide configuration. The Encryption Secret configured above is used to encrypt and store PATs securely. Users can connect using PAT through the plugin UI without any server configuration changes.
