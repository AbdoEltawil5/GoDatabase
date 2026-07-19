ALTER TABLE faq_nodes RENAME COLUMN message TO message_ar;
ALTER TABLE faq_nodes ADD COLUMN message_en TEXT;
