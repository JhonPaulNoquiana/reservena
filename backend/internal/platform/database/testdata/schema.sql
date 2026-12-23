INSERT INTO reservena.users (id,display_name) VALUES
 ('00000000-0000-4000-8000-000000000011','Sample Owner'),
 ('00000000-0000-4000-8000-000000000012','Sample Staff');
INSERT INTO reservena.businesses (id,slug,name,status,verification_status,contact_email) VALUES
 ('00000000-0000-4000-8000-000000000001','sample-kitchen','Sample Kitchen','active','verified','kitchen@example.invalid'),
 ('00000000-0000-4000-8000-000000000002','sample-catering','Sample Catering','draft','unverified',NULL);
INSERT INTO reservena.business_memberships (business_id,user_id,role,can_review_payments) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000011','owner',false),
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000012','staff',true),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000011','owner',false);
INSERT INTO reservena.capacity_pools (business_id,id,name,mode) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000021','Pickup','slot'),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000022','Catering','daily');
INSERT INTO reservena.offerings (business_id,id,pool_id,kind,name,price_centavos,deposit_type,deposit_centavos) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000031','00000000-0000-4000-8000-000000000021','product','Sample Roast',50000,'fixed',10000),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000032','00000000-0000-4000-8000-000000000022','service','Sample Catering',90000,'none',0);
INSERT INTO reservena.availability_rules (business_id,pool_id,weekday,opens_at,closes_at,capacity)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000021',5,'12:00','16:00',5);
INSERT INTO reservena.availability_exceptions (business_id,pool_id,service_date,closed)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000021','2040-12-25',true);
INSERT INTO reservena.capacity_buckets (business_id,id,pool_id,mode,service_date,starts_at,ends_at,capacity) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000041','00000000-0000-4000-8000-000000000021','slot','2040-12-24','2040-12-24 04:00Z','2040-12-24 05:00Z',5),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000042','00000000-0000-4000-8000-000000000022','daily','2040-12-24','2040-12-23 16:00Z','2040-12-24 16:00Z',7);
INSERT INTO reservena.customers (business_id,id,name,email) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000051','Sample Guest','guest@example.invalid'),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000052','Sample Guest','guest@example.invalid');
INSERT INTO reservena.reservations (business_id,id,customer_id,offering_id,pool_id,primary_bucket_id,
 booking_intent_id,reference,service_date,starts_at,ends_at,timezone,quantity,unit_price_centavos,
 total_centavos,deposit_centavos,status,created_at,hold_expires_at) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000061','00000000-0000-4000-8000-000000000051',
  '00000000-0000-4000-8000-000000000031','00000000-0000-4000-8000-000000000021','00000000-0000-4000-8000-000000000041',
  '00000000-0000-4000-8000-000000000091','SAMPLE01','2040-12-24','2040-12-24 04:00Z','2040-12-24 05:00Z','Asia/Manila',2,50000,100000,20000,
  'pending_verification','2040-12-22 16:00Z','2040-12-23 16:00Z'),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000062','00000000-0000-4000-8000-000000000052',
  '00000000-0000-4000-8000-000000000032','00000000-0000-4000-8000-000000000022','00000000-0000-4000-8000-000000000042',
  '00000000-0000-4000-8000-000000000091','SAMPLE02','2040-12-24','2040-12-23 16:00Z','2040-12-24 16:00Z','Asia/Manila',1,90000,90000,0,
  'confirmed','2040-12-22 16:00Z',NULL);
INSERT INTO reservena.reservation_allocations (business_id,reservation_id,bucket_id,pool_id,units,released_at,created_at)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000061',
 '00000000-0000-4000-8000-000000000041','00000000-0000-4000-8000-000000000021',2,'2040-12-23 00:00Z','2040-12-22 16:00Z');
INSERT INTO reservena.guest_tracking_tokens (business_id,reservation_id,token_hash,created_at,expires_at)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000061',
 decode(repeat('12',32),'hex'),'2040-12-22 16:00Z','2040-12-26 16:00Z');
INSERT INTO reservena.payments (business_id,id,reservation_id,status,amount_centavos,method,reference,submitted_at) VALUES
 ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000071','00000000-0000-4000-8000-000000000061','submitted',20000,'gcash','SAMPLE1','2040-12-22 17:00Z'),
 ('00000000-0000-4000-8000-000000000002','00000000-0000-4000-8000-000000000072','00000000-0000-4000-8000-000000000062','not_required',0,NULL,NULL,NULL);
INSERT INTO reservena.payment_proofs (business_id,payment_id,object_key,content_type,size_bytes,sha256)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000071','sample/proof.png','image/png',250,decode(repeat('34',32),'hex'));
INSERT INTO reservena.subscription_plans (id,code,name,price_centavos,interval_months)
 VALUES ('00000000-0000-4000-8000-000000000081','fixture','Fixture Plan',100000,1);
INSERT INTO reservena.business_subscriptions (business_id,plan_id,status,period_start,period_end,trial_ends_at,price_centavos)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000081','trial','2040-12-01 00:00Z','2040-12-31 00:00Z','2040-12-08 00:00Z',100000);
INSERT INTO reservena.audit_events (business_id,actor_id,action,resource_type,resource_id,outcome)
 VALUES ('00000000-0000-4000-8000-000000000001','00000000-0000-4000-8000-000000000012','payment.submitted','payment','00000000-0000-4000-8000-000000000071','success');
INSERT INTO reservena.idempotency_records (business_id,principal_hash,operation,key_hash,request_hash,reservation_id,created_at,expires_at)
 VALUES ('00000000-0000-4000-8000-000000000001',decode(repeat('56',32),'hex'),'reservation.create',
 decode(repeat('78',32),'hex'),decode(repeat('90',32),'hex'),'00000000-0000-4000-8000-000000000061',
 '2040-12-22 16:00Z','2040-12-23 16:00Z');
