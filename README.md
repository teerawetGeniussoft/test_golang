# test_golang
Internship Golang

# Create Table
CREATE TABLE public."user" (
	id SERIAL PRIMARY KEY,
	first_name varchar NULL,
	last_name varchar NULL,
	ref_id varchar NULL
);

# Insert Data
INSERT INTO public."user"
(first_name, last_name, ref_id)
VALUES
('Aa_name', 'Aa_last_name', 'A01'),
('Bb_name', 'Bb_last_name', 'A02'),
('Cc_name', 'Cc_last_name', 'A03'),
('Dd_name', 'Dd_last_name', 'A04');

# Logic
## 1. ทำการ Query ข้อมูลจาก Database
## 2. ทำการดึงข้อมูลจากไฟล์ Json ที่อยู่ใน package user_detail
## 3. ทำการ Mapping ข้อมูลที่ได้จาก Database และ ไฟล์ Json โดยใช้ Key refID
## 4. ทำการเรียงข้อมูลข้อมูล Response ในรูปแบบ DESC

# Ex. Response
{
    "userResponses": [
        {
            "firstName": "TestFirstName",
            "lastName": "TestLastName",
            "position": "TestPosition"
        }
    ]
}