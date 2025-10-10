## API Endpoints

### Authentication
- `POST /api/v1/users/signup` - User registration
- `POST /api/v1/users/login` - User login
- `POST /api/v1/users/logout` - User logout
- `GET /api/v1/users/profile` - Get user profile (requires auth)

### Projects
- `GET /api/v1/projects` - List all projects (public)
- `POST /api/v1/projects` - Create a new project (requires auth)
- `GET /api/v1/projects/{id}` - Get project details (requires auth)
- `GET /api/v1/projects/user` - Get user's projects (requires auth). //Invalid project ID
- `GET /api/v1/projects/{id}/bids` - Get project bids (public)

### Bids
- `GET /api/v1/bids` - List all bids (public)
- `POST /api/v1/bids` - Create a new bid (requires auth)
- `GET /api/v1/bids/{id}` - Get bid details (requires auth)
- `GET /api/v1/bids/user` - Get user's bids (requires auth)

## Request/Response Examples

### User Signup
```json
POST /api/v1/users/signup
{
  "full_name": "John Doe",
  "email": "john@example.com",
  "phone_no": "1234567890",
  "password": "password123"
}
```

### Create Project
```json
POST /api/v1/projects
Authorization: Bearer <jwt_token>
{
  "title": "Project with Images Test",
  "description": "how are you",
  "images": [
    {
      "image_url": "https://example.com/image1.jpg",
      "image_alt_text": "Main project image",
      "display_order": 1
    },
    {
      "image_url": "https://example.com/image2.jpg", 
      "image_alt_text": "Secondary project image",
      "display_order": 2
    }
  ],
  "base_price": 5000.00,
  "end_date": "2025-12-31T23:59:59Z"
}
```

### Create Bid
```json
POST /api/v1/bids
Authorization: Bearer <jwt_token>
{
  "project_id": 1,
  "bid_amount": 5500.00
}
```

