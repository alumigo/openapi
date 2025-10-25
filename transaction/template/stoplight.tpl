<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8" />
    <meta name="referrer" content="same-origin" />
    <meta name="viewport" content="width=device-width, initial-scale=1, shrink-to-fit=no" />
    <title>{{.Title}}</title>
    <!-- Embed elements Elements via Web Component -->
    <link href="https://unpkg.com/@stoplight/elements/styles.min.css" rel="stylesheet" />
    <script src="https://unpkg.com/@stoplight/elements/web-components.min.js"
            ></script>
</head>
<body style="height: 100vh;">

<elements-api
        apiDescriptionUrl="{{.Path}}"
        router="hash"
        layout="sidebar"
        tryItCredentialsPolicy="same-origin"
/>

</body>
</html>

