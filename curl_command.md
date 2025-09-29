```sh
curl -X POST http://localhost:8080/jobs \
-H "Content-Type: application/json" \
-d '{
    "Title": "Software Engineer",
    "Company": "Tech Corp",
    "SalaryRange": "100000-120000",
    "Location": "New York, NY",
    "JobDescription": "Develop and maintain software applications.",
    "Qualifications": "Bachelor\'s degree in Computer Science or related field.",
    "JobImages": ["image1.jpg", "image2.jpg"],
    "JobVideos": ["video1.mp4", "video2.mp4"],
    "ForRef": "REF12345",
    "TBImages": ["tbimage1.jpg", "tbimage2.jpg"]
}'

curl -X POST http://localhost:8080/login \
-H "Content-Type: application/json" \
-d '{
    "email": "example@company.com",
    "password": "password123"
}'

curl -X POST http://localhost:8080/register \
-H "Content-Type: application/json" \
-d '{
    "name": "Tech Corp",
    "email": "example@company.com",
    "password": "password123"
}'

curl -X GET http://localhost:8080/dashboard
```

```sh
curl -X GET http://localhost:8080/api
```

```sh
curl -X GET "http://localhost:8080/api/greet?name=YourName"
```

