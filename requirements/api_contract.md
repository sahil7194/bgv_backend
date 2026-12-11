//start master table

//login 
 {
   "email" : "test@user.com",
   "password" : "test@123"
 }

 //forget password 
 {
   "email" : "test@user.com"
 }

 //reset password 
 {
   "token" : "fnejrje2323bujbf",
   "password": "test@123"
   "confomr_password": "test@123"
 }

// create and update user
 {
    "first_name" :"test",
    "last_name" :"test",
    "gender" : "male",
    "date_of_birth" : "30-08-1999",
    "email": "test@user.com",
    "mobile" : 1234567890,
    "password": "test@123",
    "is_active": true,
    "team_id" : 1,
    "level_id" : 2
 }


 //list of users 
 [
   {
      "id" : 123,
      "first_name" :"test",
      "last_name" :"test",
      "gender" : "male",
      "date_of_birth" : "30-08-1999",
      "email": "test@user.com",
      "mobile" : 1234567890,
      "is_active": true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
      "team" :{
        "id" : 1
        "name" : "test one"
      },
      "level" : {
        "id" : 1
        "name" : "test one"
      }
   }
 ]


/// master tables 

//create and update teams 
{
  "name" : "test team"
  "is_active" : true
}

//list teams 
[
  {
      "id" : 1
      "name" : "test team"
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]

//create and update levels 
{
  "name" : "test level",
  "team_id" : 1 
  "is_active" : true
}

//list teams 
[
  {
      "id" : 1
      "name" : "test level"
      "is_active" : true,
      "team" : {
      "id" : 1,
      "name" : "test team"
      }
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]


//create and update address_type 
{
  "name" : "test address_type"
  "is_active" : true
}

//list address type  
[
  {
      "id" : 1
      "name" : "test address_type"
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]

//create and update country 
{
  "name" : "test country"
  "is_active" : true
}

//list country  
[
  {
      "id" : 1
      "name" : "test country"
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]

//create and update contact type 
{
  "name" : "test contact type"
  "is_active" : true
}

//list contact type  
[
  {
      "id" : 1
      "name" : "test contact type"
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]


//create and update state 
{
  "name" : "test state"
  "country_id" :12
  "is_active" : true
}

//list state  
[
  {
      "id" : 1
      "name" : "test state",
      "country":{
      "id" :1,
      "name" "test country"
      }
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]

//create and update district 
{
  "name" : "test district"
  "state_id" :12
  "is_active" : true
}

//list district  
[
  {
      "id" : 1
      "name" : "test district",
      "state":{
      "id" :1,
      "name" "test state"
      }
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]

//create and update taluka 
{
  "name" : "test taluka"
  "district_id" :12
  "is_active" : true
}

//list taluka  
[
  {
      "id" : 1
      "name" : "test taluka",
      "district":{
      "id" :1,
      "name" "test district"
      }
      "is_active" : true,
      "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
    }
]


//create and update verification status 
{
   "title" : "test title",
   "description" : "test description",
   "type": "test type",
   "show_on_report" : "test verification title"
   "is_active" : true
}

//list of verification 
[
  {
  "id" :1
   "title" : "test title",
   "description" : "test description",
   "type": "test type",
   "show_on_report" : "test verification title"
   "is_active" : true,
    "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
}
]

////end of master tables

//create and update address 
{
  "address_type_id" : "1",
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
  "country_id" : 1,
  "state_id" : 1,
  "district_id" : 1,
  "taluka_id" : 1,
}

//list of address 
[
{
  "address_type_id" : "1",
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
  "country" : {
  "id" : 1,
  "name" : "test"
  },
  "state" : {
  "id" : 1,
  "name" : "test"
  },
  "district" : {
  "id" : 1,
  "name" : "test"
  },
  "taluka" : {
  "id" : 1,
  "name" : "test"
  },
  "created_at" : "2026-11-02T09:17:24",
      "updated_at" : "2026-11-02T09:17:24"
}
]


//create and update company
{
  "name" : "tst ",
  "offical_name":"offical company name",
  "website": "www.test.com";
  "is_active": true,
  "registered_address" : {
  "address_type_id" : "1",
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
  "country_id" : 1,
  "state_id" : 1,
  "district_id" : 1,
  "taluka_id" : 1,
},
  "corporate_address" : {
  "address_type_id" : "1",
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
  "country_id" : 1,
  "state_id" : 1,
  "district_id" : 1,
  "taluka_id" : 1,
}
}

// list of company 
[
  {
    "name" : "tst ",
    "offical_name":"offical company name",
    "website": "www.test.com";
    "is_active": true,
    "created_at" : "2026-11-02T09:17:24",
    "updated_at" : "2026-11-02T09:17:24"
  }
]

// show company 
{
  "name" : "tst ",
  "offical_name":"offical company name",
  "website": "www.test.com";
  "is_active": true,
  "registered_address" : {
  "address_type" : {
  "id" : 1,
  "name" : "test"
  },
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
  "country" : {
  "id" : 1,
  "name" : "test"
  },
  "state" : {
  "id" : 1,
  "name" : "test"
  },
  "district" : {
  "id" : 1,
  "name" : "test"
  },
  "taluka" : {
  "id" : 1,
  "name" : "test"
  },
},
  "corporate_address" : {
  "address_type_id" : "1",
  "line_one": "bcjd cekn",
  "line_two": "bcjd cekn",
  "pin_code": "1234456",
  "is_active: true
 "country" : {
  "id" : 1,
  "name" : "test"
  },
  "state" : {
  "id" : 1,
  "name" : "test"
  },
  "district" : {
  "id" : 1,
  "name" : "test"
  },
  "taluka" : {
  "id" : 1,
  "name" : "test"
  },
}
}


//create and update lots 
{
  "name" :"losts"
  "is_active" : true,
  "company_id": 1
}

//list of lost 
[
{
  "id" : 1
  "name" :"losts"
  "is_active" : true,
  "company": {
  "id" : 1,
  "name" : "Company name "
  },
      "created_at" : "2026-11-02T09:17:24",
    "updated_at" : "2026-11-02T09:17:24"
}
]

// create and update contacts 
{
  "name" : "test name", 
  "email" : "test@user.com",
  "company_id": 1,
  "contact_type_id": 1
  "is_helpfull": true,
  "is_active" : true
}

//list of contacts
[
  {
  "id" : 12,
  "name" : "test name", 
  "email" : "test@user.com",
  "company": {
    "id" : 1,
    "name" : "company",
  },
  "contact_type_id": {
    "id" : 1,
    "name" : "company",
  },
  "is_helpfull": true,
  "is_active" : true,
   "created_at" : "2026-11-02T09:17:24",
    "updated_at" : "2026-11-02T09:17:24"
}
]


//create and update employees (no password: employees don't sign in)
{
"first_name" :"test",
    "last_name" :"test",
    "gender" : "male",
    "date_of_birth" : "30-08-1999",
    "email": "test@user.com",
    "mobile" : 1234567890,
    "is_active": true,
    "company_id: 1
    "lot_id": 1
}

//list of employees 
// filters: search, company_id, lot_id, is_active, check_status (overall check status, see verification summary)
[
{
"id":1,
"first_name" :"test",
    "last_name" :"test",
    "gender" : "male",
    "date_of_birth" : "30-08-1999",
    "email": "test@user.com",
    "mobile" : 1234567890,
    "is_active": true,
    "company_id: {
     "id" : 1,
     "name" : "test"
    },
    "lot_id": {
     "id" : 1,
     "name" : "test"
    },
    "created_at" : "2026-11-02T09:17:24",
    "updated_at" : "2026-11-02T09:17:24"
}
]


// for each verification 
create and update 
{
   "verification_status_id":1,
   "employee_id": 1,
   "clinet_review": "vnsjbnkjcvkbwk",
    "initiated_at:  "2026-11-02T09:17:24"
}

list 
[
  {
  "id" : 1
   "verification_status": {
     "id" :1,
     "name": "test"
   },
   "employee_id": {
     "id" :1,
     "name": "test"
   },
   "clinet_review": "vnsjbnkjcvkbwk",
    "initiated_at:  "2026-11-02T09:17:24"
}
]


// Type-specific verification fields
Every *-verifications create/update body also takes that type's own columns, by
column name. Send only what changes on update: a missing key keeps its value,
null clears it (true/false fields become false, lists become []).
Show and list return them too. A relation (`state_id`, `district_id`,
`country_id`, `company_id`) also comes back as `state` etc. with {"id", "name"}.
pcc portal_password is stored encrypted, returned by show only, never by list.

example (address-verifications):
{
   "verification_status_id": 1,
   "employee_id": 1,
   "qa_required": true,
   "current_address": "1 Test Road",
   "state_id": 1,
   "district_id": 2,
   "vendor_price": 1250.50,
   "sent_on": "2026-12-01T00:00:00",
   "proof_file": "uploads/30c7fdbe79b52db493ee282f-proof.pdf",
   "attachments": ["uploads/6b1f0c2d9e8a7b6c5d4e3f21-photo.jpg"]
}

columns:
address-verifications:
  qa_required: true/false
  qa_status: text
  qa_comments: text
  internal_notes: text
  area_type: text
  case_type: text
  current_address: text
  reference_name: text
  reference_number: text
  reference_relation: text
  post_office: text
  india_post_id: text
  nearest_police_station: text
  state_id: id
  district_id: id
  pincode: text
  landmark: text
  duration_of_stay: text
  language: text
  verification_mode: text
  vendor_name: text
  vendor_price: amount
  sent_on: date-time YYYY-MM-DDTHH:MM:SS
  verification_date: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  proof_file: upload path
  attachments: list of upload paths

document-verifications:
  qa_required: true/false
  document_type: text
  doc_number: text
  name: text
  issue_date: date DD-MM-YYYY
  expiry_date: date DD-MM-YYYY
  issuing_authority: text
  internal_notes: text
  completed_at: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  front_file: upload path
  back_file: upload path
  proof_file: upload path
  attachments: list of upload paths

education-verifications:
  qa_required: true/false
  internal_notes: text
  college_name: text
  institute: text
  sub_institute: text
  course_name: text
  course_level: text
  course_status: text
  education_discipline: text
  enrollment_number: text
  cgpa: text
  passing_year: year
  methodology: text
  country_id: id
  payment_reference_number: text
  india_post_id: text
  vendor_name: text
  sent_on: date-time YYYY-MM-DDTHH:MM:SS
  completed_at: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  payment_reference_proof_file: upload path
  proof_file: upload path
  degree_file: upload path
  marksheet_file: upload path
  documents: list of upload paths

employment-verifications:
  internal_notes: text
  employment_type: text
  methodology: text
  country_id: id
  company_id: id
  company_name: text
  employee_code: text
  joining_date: date DD-MM-YYYY
  last_date: date DD-MM-YYYY
  designation: text
  department: text
  salary: text
  supervisor_title: text
  supervisor_name: text
  supervisor_number: text
  supervisor_email: text
  hr_name: text
  hr_number: text
  hr_email: text
  payment_reference_number: text
  verification_date: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  consent_form_file: upload path
  payment_reference_proof_file: upload path
  screenshots: list of upload paths
  proof_file: upload path
  appointment_letter_file: upload path
  payslips: list of upload paths
  resignation_letter_file: upload path
  acceptance_letter_file: upload path

icr-verifications:
  remarks: text
  qa_required: true/false
  icr_type: text
  address: text
  state_id: id
  district_id: id
  landmark: text
  pincode: text
  internal_notes: text
  completed_at: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  front_file: upload path
  back_file: upload path
  proof_screenshots: list of upload paths

identity-verifications:
  qa_required: true/false
  document_type: text
  doc_number: text
  name: text
  father_name: text
  dob: date DD-MM-YYYY
  address: text
  state_id: id
  district_id: id
  pincode: text
  internal_notes: text
  completed_at: date-time YYYY-MM-DDTHH:MM:SS
  front_file: upload path
  back_file: upload path
  proof_file: upload path

pcc-verifications:
  address: text
  state_id: id
  district_id: id
  landmark: text
  pincode: text
  police_station: text
  pcc_application_number: text
  payment_reference_number: text
  official_fees: amount
  payment_mode: text
  portal_login_id: text
  portal_password: text, encrypted
  application_date: date DD-MM-YYYY
  report_date: date DD-MM-YYYY
  india_post_id_application: text
  india_post_id_report: text
  document_type: text
  authority: text
  vendor_name: text
  sent_to_vendor_on: date-time YYYY-MM-DDTHH:MM:SS
  reference_details: text
  marital_status: text
  designation: text
  mother_name: text
  sub_division: text
  block: text
  tehsil: text
  patwar_circle: text
  email: text
  residing_from: date DD-MM-YYYY
  residing_to: date DD-MM-YYYY
  payment_screenshot_file: upload path
  application_screenshot_file: upload path
  pcc_report_file: upload path
  signature_file: upload path
  photo_file: upload path
  authority_document_file: upload path
  birth_certificate_file: upload path
  attachments: list of upload paths

reference-verifications:
  qa_required: true/false
  reference_type: text
  comments: text
  reference_name: text
  reference_company_name: text
  association_with_reference: text
  reference_number: text
  reference_email: text
  known_since: text
  source: text
  work_performance: text
  professionalism: text
  teamwork: text
  potential_red_flags: text
  potential_red_flag_remarks: text
  integrity_issues: text
  integrity_issue_remarks: text
  specific_achievements: text
  reason_for_leaving: text
  verification_date: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_raised_on: date-time YYYY-MM-DDTHH:MM:SS
  insufficiency_cleared_on: date-time YYYY-MM-DDTHH:MM:SS
  proof_file: upload path
  attachments: list of upload paths

// Uploads (signed in)
POST /api/uploads   multipart/form-data, one field "file": JPG, PNG, WebP, GIF or PDF, at most UPLOAD_MAX_MB (10)
response
{
   "path": "uploads/30c7fdbe79b52db493ee282f-proof.pdf",
   "name": "proof.pdf",
   "size": 18234,
   "content_type": "application/pdf"
}
GET /api/uploads/{name}   the file itself (path without "uploads/" is the name)

// Verification summary (signed in)
GET /api/verification-summary?company_id=&lot_id=&employee_ids=1,2,3
Statuses, best to worst: cleared, closed, initiated, in_progress, on_hold, insufficient,
discrepancy; not_started = no record yet. A check's status is the worst of its records,
an employee's overall status the worst of their checks. Mapped from the
verification status's type (pending, in_progress, on_hold, insufficient, closed).
response
{
   "employees": 48,
   "overall": {"not_started": 2, "cleared": 33, "closed": 0, "initiated": 6, "in_progress": 3,
               "on_hold": 0, "insufficient": 2, "discrepancy": 2},
   "items": [   // only for employee_ids (at most 100)
     {"employee_id": 1, "overall": "in_progress", "checks": {"identity": "cleared", "address": "in_progress"}}
   ]
}
