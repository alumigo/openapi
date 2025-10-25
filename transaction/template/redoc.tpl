<!DOCTYPE html>
<html>
<head>
    <title>{{.Title}}</title>
    <meta charset="utf-8" />
    <script src="https://cdn.redoc.ly/redoc/latest/bundles/redoc.standalone.js"></script>
</head>
<body>
<!-- Container where Redoc renders -->
<redoc spec-url="{{.Path}}"></redoc>
<script>
    Redoc.init('{{.Path}}', {}, document.querySelector('redoc'));
</script>
</body>
</html>