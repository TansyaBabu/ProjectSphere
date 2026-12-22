--
-- PostgreSQL database dump
--


-- Dumped from database version 16.15 (Ubuntu 16.15-0ubuntu0.24.04.1)
-- Dumped by pg_dump version 16.15 (Ubuntu 16.15-0ubuntu0.24.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: attachments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attachments (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    file_name character varying NOT NULL,
    storage_key character varying NOT NULL,
    content_type character varying NOT NULL,
    size_bytes bigint NOT NULL,
    sha256 character varying NOT NULL,
    uploaded_by uuid NOT NULL,
    task_id uuid NOT NULL,
    CONSTRAINT attachments_size_valid CHECK ((size_bytes >= 0))
);


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid,
    actor_id uuid,
    actor_name character varying DEFAULT ''::character varying NOT NULL,
    action character varying NOT NULL,
    entity_type character varying NOT NULL,
    entity_id uuid,
    project_id uuid,
    summary character varying NOT NULL,
    ip character varying DEFAULT ''::character varying NOT NULL
);


--
-- Name: comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.comments (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    body character varying NOT NULL,
    author_id uuid NOT NULL,
    task_id uuid NOT NULL
);


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    kind character varying NOT NULL,
    message character varying NOT NULL,
    read_at timestamp with time zone,
    user_id uuid NOT NULL,
    project_id uuid,
    task_id uuid
);


--
-- Name: platform_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_settings (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    key character varying NOT NULL,
    value character varying NOT NULL
);


--
-- Name: project_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_members (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    project_id uuid NOT NULL,
    user_id uuid NOT NULL
);


--
-- Name: projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.projects (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    name character varying NOT NULL,
    code character varying NOT NULL,
    description character varying DEFAULT ''::character varying NOT NULL,
    status character varying DEFAULT 'planning'::character varying NOT NULL,
    priority character varying DEFAULT 'medium'::character varying NOT NULL,
    start_date date,
    end_date date,
    manager_id uuid NOT NULL,
    created_by uuid NOT NULL,
    CONSTRAINT projects_dates_ordered CHECK (((end_date IS NULL) OR (start_date IS NULL) OR (end_date >= start_date))),
    CONSTRAINT projects_priority_valid CHECK (((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'critical'::character varying])::text[]))),
    CONSTRAINT projects_status_valid CHECK (((status)::text = ANY ((ARRAY['planning'::character varying, 'active'::character varying, 'on_hold'::character varying, 'completed'::character varying, 'cancelled'::character varying])::text[])))
);


--
-- Name: role_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.role_permissions (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    role character varying NOT NULL,
    permission character varying NOT NULL,
    allowed boolean NOT NULL,
    CONSTRAINT role_permissions_role_valid CHECK (((role)::text = ANY ((ARRAY['project_manager'::character varying, 'team_member'::character varying])::text[])))
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version text NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sessions (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    ip character varying DEFAULT ''::character varying NOT NULL,
    user_agent character varying DEFAULT ''::character varying NOT NULL,
    user_id uuid NOT NULL
);


--
-- Name: support_grants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.support_grants (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    reason character varying NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    granted_by uuid NOT NULL
);


--
-- Name: tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tasks (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    tenant_id uuid NOT NULL,
    title character varying NOT NULL,
    description character varying DEFAULT ''::character varying NOT NULL,
    status character varying DEFAULT 'todo'::character varying NOT NULL,
    priority character varying DEFAULT 'medium'::character varying NOT NULL,
    due_date date,
    completed_at timestamp with time zone,
    project_id uuid NOT NULL,
    assignee_id uuid,
    created_by uuid NOT NULL,
    CONSTRAINT tasks_completed_when_done CHECK ((((status)::text = 'done'::text) = (completed_at IS NOT NULL))),
    CONSTRAINT tasks_priority_valid CHECK (((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'critical'::character varying])::text[]))),
    CONSTRAINT tasks_status_valid CHECK (((status)::text = ANY ((ARRAY['todo'::character varying, 'in_progress'::character varying, 'in_review'::character varying, 'blocked'::character varying, 'done'::character varying])::text[])))
);


--
-- Name: tenants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tenants (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name character varying NOT NULL,
    slug character varying NOT NULL,
    contact_name character varying NOT NULL,
    contact_email character varying NOT NULL,
    contact_phone character varying DEFAULT ''::character varying NOT NULL,
    address character varying DEFAULT ''::character varying NOT NULL,
    website character varying DEFAULT ''::character varying NOT NULL,
    status character varying DEFAULT 'active'::character varying NOT NULL,
    CONSTRAINT tenants_slug_format CHECK (((slug)::text ~ '^[a-z0-9]+(-[a-z0-9]+)*$'::text)),
    CONSTRAINT tenants_status_valid CHECK (((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying])::text[])))
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    name character varying NOT NULL,
    email character varying NOT NULL,
    password_hash character varying NOT NULL,
    role character varying NOT NULL,
    job_title character varying DEFAULT ''::character varying NOT NULL,
    phone character varying DEFAULT ''::character varying NOT NULL,
    active boolean DEFAULT true NOT NULL,
    last_login_at timestamp with time zone,
    tenant_id uuid,
    CONSTRAINT users_email_lowercase CHECK (((email)::text = lower((email)::text))),
    CONSTRAINT users_role_valid CHECK (((role)::text = ANY ((ARRAY['super_admin'::character varying, 'org_admin'::character varying, 'project_manager'::character varying, 'team_member'::character varying])::text[]))),
    CONSTRAINT users_tenant_matches_role CHECK ((((role)::text = 'super_admin'::text) = (tenant_id IS NULL)))
);


--
-- Data for Name: attachments; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.attachments (id, created_at, updated_at, tenant_id, file_name, storage_key, content_type, size_bytes, sha256, uploaded_by, task_id) FROM stdin;
340aca6e-1e13-4f46-9a4e-397f7f2a9baf	2026-12-18 10:25:55.743536+05:30	2026-12-18 10:25:55.743536+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	review-notes.txt	19b0ad14-175b-4772-92c5-b2b6ddfbac6c/9c41b598-a9f9-412c-97b1-023ac4921d58	text/plain; charset=utf-8	137	1e87d1cd3dbbb82a5c8074b0125849a3950ab11775957468d20fa5e2a1f93bda	491f53dc-9f79-4149-983c-a29648909333	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
\.


--
-- Data for Name: audit_logs; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.audit_logs (id, created_at, updated_at, tenant_id, actor_id, actor_name, action, entity_type, entity_id, project_id, summary, ip) FROM stdin;
8246f5af-8942-40b3-b385-633a51bbced2	2026-12-18 10:25:52.707396+05:30	2026-12-18 10:25:52.707396+05:30	\N	00000000-0000-0000-0000-000000000000	Platform Admin	tenant.created	tenant	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	\N	Registered Meridian Infrastructure	
6b549d2d-5297-46cd-a127-8d967016bd22	2026-12-18 10:25:52.939593+05:30	2026-12-18 10:25:52.939593+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.login	user	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	\N	Anita Deshmukh signed in	127.0.0.1
dcf6343a-2c29-436e-9a31-1e5990c773c1	2026-12-18 10:25:53.168366+05:30	2026-12-18 10:25:53.168366+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	\N	Added Rohan Kulkarni as project manager	127.0.0.1
78ca1ec3-303c-4570-a21e-6146baccb337	2026-12-18 10:25:53.394203+05:30	2026-12-18 10:25:53.394203+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	user.login	user	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	\N	Rohan Kulkarni signed in	127.0.0.1
74fb12de-e0f0-448f-a117-89d3bd267ebd	2026-12-18 10:25:53.618163+05:30	2026-12-18 10:25:53.618163+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	\N	Added Priya Nair as project manager	127.0.0.1
2f75635a-5a1e-4535-805a-3f3c6c622407	2026-12-18 10:25:53.843011+05:30	2026-12-18 10:25:53.843011+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	user.login	user	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	\N	Priya Nair signed in	127.0.0.1
50496b43-d55e-4b4b-9d33-13a28292329d	2026-12-18 10:25:54.070042+05:30	2026-12-18 10:25:54.070042+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	491f53dc-9f79-4149-983c-a29648909333	\N	Added Karthik Iyer as team member	127.0.0.1
dbaa0d3f-f059-4e50-8ec9-8fd99c4595b9	2026-12-18 10:25:54.301333+05:30	2026-12-18 10:25:54.301333+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	user.login	user	491f53dc-9f79-4149-983c-a29648909333	\N	Karthik Iyer signed in	127.0.0.1
d3c4c6f8-d73b-4195-bb6a-a71bc45fd7a8	2026-12-18 10:25:54.531871+05:30	2026-12-18 10:25:54.531871+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	dd37845d-c300-4340-9ee3-3aa909ee4088	\N	Added Sneha Patil as team member	127.0.0.1
3b48503e-cc6a-465a-b99d-9c59cb0934f4	2026-12-18 10:25:54.772019+05:30	2026-12-18 10:25:54.772019+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dd37845d-c300-4340-9ee3-3aa909ee4088	Sneha Patil	user.login	user	dd37845d-c300-4340-9ee3-3aa909ee4088	\N	Sneha Patil signed in	127.0.0.1
17031d31-1a75-4145-b3fb-97a0e63732c1	2026-12-18 10:25:55.004466+05:30	2026-12-18 10:25:55.004466+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	\N	Added Imran Shaikh as team member	127.0.0.1
51d20b65-6224-4cc5-b1ae-794ec87b6b6d	2026-12-18 10:25:55.23975+05:30	2026-12-18 10:25:55.23975+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	Imran Shaikh	user.login	user	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	\N	Imran Shaikh signed in	127.0.0.1
f0b122e5-9eec-4d96-9d49-bd2696bfae08	2026-12-18 10:25:55.471841+05:30	2026-12-18 10:25:55.471842+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	db12c9e2-6707-42ce-97a5-5bb84ba59f5e	Anita Deshmukh	user.created	user	f5171365-566e-49c4-9fff-7972be5d3c47	\N	Added Divya Menon as team member	127.0.0.1
7437d0e2-bdff-4c60-a2eb-f2fa3e03fb16	2026-12-18 10:25:55.697097+05:30	2026-12-18 10:25:55.697098+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	f5171365-566e-49c4-9fff-7972be5d3c47	Divya Menon	user.login	user	f5171365-566e-49c4-9fff-7972be5d3c47	\N	Divya Menon signed in	127.0.0.1
4a0fb817-09f3-4b7f-9a70-1469792819b9	2026-12-18 10:25:55.700736+05:30	2026-12-18 10:25:55.70075+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.created	project	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created project Riverside Metro Station	127.0.0.1
646b7065-4a49-4bb0-ac6c-453a78f5918f	2026-12-18 10:25:55.707362+05:30	2026-12-18 10:25:55.707362+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.member_added	project	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Added Karthik Iyer to Riverside Metro Station	127.0.0.1
910062f4-1a6f-44c7-b794-64188da7eed4	2026-12-18 10:25:55.71099+05:30	2026-12-18 10:25:55.71099+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.member_added	project	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Added Sneha Patil to Riverside Metro Station	127.0.0.1
a240980c-d59c-483d-a06a-31fd0995f905	2026-12-18 10:25:55.715391+05:30	2026-12-18 10:25:55.715391+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.member_added	project	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Added Imran Shaikh to Riverside Metro Station	127.0.0.1
8498fd61-e880-4756-b6ca-89df817f3433	2026-12-18 10:25:55.71918+05:30	2026-12-18 10:25:55.71918+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	fa494f84-bee1-45cc-8f87-4a80c27a0154	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Survey the east embankment	127.0.0.1
6abeda1d-f298-495c-a763-40c8d79fe957	2026-12-18 10:25:55.723932+05:30	2026-12-18 10:25:55.723932+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	Imran Shaikh	task.status_changed	task	fa494f84-bee1-45cc-8f87-4a80c27a0154	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Moved task Survey the east embankment from to do to done	127.0.0.1
ad1175fd-3bdc-4371-a8bd-529814fb7f0f	2026-12-18 10:25:55.72907+05:30	2026-12-18 10:25:55.72907+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	Imran Shaikh	comment.created	comment	5a4d38d8-7986-4c67-acb0-33782d993e76	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Commented on Survey the east embankment	127.0.0.1
887255fd-9d4f-45c7-8d98-248dba2982ce	2026-12-18 10:25:55.733094+05:30	2026-12-18 10:25:55.733094+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	2ec4f02b-aea5-4d18-8c07-3a356a240f9d	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Finalise platform load calculations	127.0.0.1
8a34e9f9-6d6e-41e0-9133-2259e9e2bfd4	2026-12-18 10:25:55.736187+05:30	2026-12-18 10:25:55.736188+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	task.status_changed	task	2ec4f02b-aea5-4d18-8c07-3a356a240f9d	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Moved task Finalise platform load calculations from to do to in review	127.0.0.1
ba4bb2fa-0353-4297-9404-a513e10e6358	2026-12-18 10:25:55.739641+05:30	2026-12-18 10:25:55.739641+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	comment.created	comment	829c7048-9788-4fad-8360-0e5c7bd30928	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Commented on Finalise platform load calculations	127.0.0.1
1c8eaa42-6cae-423c-89ff-dd0e228a0a98	2026-12-18 10:25:55.745637+05:30	2026-12-18 10:25:55.745637+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	attachment.uploaded	attachment	340aca6e-1e13-4f46-9a4e-397f7f2a9baf	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Uploaded review-notes.txt to Finalise platform load calculations	127.0.0.1
ba71e2c7-a935-4cf3-95f3-3930e455c469	2026-12-18 10:25:55.749236+05:30	2026-12-18 10:25:55.749236+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	comment.created	comment	f65d2aa3-2384-42e4-ab0a-f0fc56fc01fa	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Commented on Finalise platform load calculations	127.0.0.1
6eec98b5-c26e-47df-80d9-b2288e980225	2026-12-18 10:25:55.751292+05:30	2026-12-18 10:25:55.751293+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Submit flood barrier drawings	127.0.0.1
bd9866be-3180-46c2-a719-6ad253eed9b5	2026-12-18 10:25:55.753565+05:30	2026-12-18 10:25:55.753565+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	task.status_changed	task	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Moved task Submit flood barrier drawings from to do to in progress	127.0.0.1
83796a99-d59d-456e-9ccc-54dd53026373	2026-12-18 10:25:55.756324+05:30	2026-12-18 10:25:55.756324+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	491f53dc-9f79-4149-983c-a29648909333	Karthik Iyer	comment.created	comment	8144adfa-82ae-477a-9a64-d3a7ea254bb5	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Commented on Submit flood barrier drawings	127.0.0.1
b28ff9d9-7b14-4c8c-a1c4-4eb139664b24	2026-12-18 10:25:55.757993+05:30	2026-12-18 10:25:55.757994+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	71558612-e77b-4a1e-af75-d668a03a8bd8	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Agree site access with the port office	127.0.0.1
ad41d48b-0a29-42fe-af07-07ec45c2e409	2026-12-18 10:25:55.760514+05:30	2026-12-18 10:25:55.760514+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dd37845d-c300-4340-9ee3-3aa909ee4088	Sneha Patil	task.status_changed	task	71558612-e77b-4a1e-af75-d668a03a8bd8	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Moved task Agree site access with the port office from to do to blocked	127.0.0.1
fd6c672f-b054-46a3-82b5-a64b743a3489	2026-12-18 10:25:55.762609+05:30	2026-12-18 10:25:55.762609+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dd37845d-c300-4340-9ee3-3aa909ee4088	Sneha Patil	comment.created	comment	69591f15-fa8a-4a3e-a4e5-e1911f6c89a0	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Commented on Agree site access with the port office	127.0.0.1
e1992b84-8fbd-4969-8e5b-53c9432b359c	2026-12-18 10:25:55.764542+05:30	2026-12-18 10:25:55.764542+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	91d69413-54f1-48bd-bf90-46a854567a74	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Plan the night-shift schedule	127.0.0.1
17833702-906e-479f-824d-edd68067b55f	2026-12-18 10:25:55.76712+05:30	2026-12-18 10:25:55.76712+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	e9554f64-ab84-4df6-8dfb-ca15982bb2b3	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Map underground utilities	127.0.0.1
68d2868e-b4e6-4a50-a345-7ba924416024	2026-12-18 10:25:55.769731+05:30	2026-12-18 10:25:55.769731+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	Imran Shaikh	task.status_changed	task	e9554f64-ab84-4df6-8dfb-ca15982bb2b3	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Moved task Map underground utilities from to do to in progress	127.0.0.1
83a1b7e1-d648-441c-9f00-1fe339d41ee8	2026-12-18 10:25:55.773055+05:30	2026-12-18 10:25:55.773055+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	b8dbd386-6a5f-451b-903f-1dd40f9cb231	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	Created task Order temporary lighting	127.0.0.1
9a600f54-42c5-4f95-a051-163d908dd1a9	2026-12-18 10:25:55.775102+05:30	2026-12-18 10:25:55.775103+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.created	project	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created project Field Inspection App	127.0.0.1
9a7288e6-8787-40f6-a488-18d7570e4ec2	2026-12-18 10:25:55.777389+05:30	2026-12-18 10:25:55.777389+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.member_added	project	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Added Divya Menon to Field Inspection App	127.0.0.1
1360de52-7793-43b1-8161-2cddb27b2494	2026-12-18 10:25:55.780199+05:30	2026-12-18 10:25:55.780199+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.member_added	project	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Added Imran Shaikh to Field Inspection App	127.0.0.1
de574465-c7e9-460c-aebc-07764f5aee64	2026-12-18 10:25:55.783634+05:30	2026-12-18 10:25:55.783635+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	04f9721e-c665-46fe-97c8-bb5586493e97	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created task Interview site supervisors	127.0.0.1
8b79f20f-fea2-40cb-aa82-911a607c1735	2026-12-18 10:25:55.786983+05:30	2026-12-18 10:25:55.786983+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	f5171365-566e-49c4-9fff-7972be5d3c47	Divya Menon	task.status_changed	task	04f9721e-c665-46fe-97c8-bb5586493e97	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Moved task Interview site supervisors from to do to done	127.0.0.1
acee439b-07d7-4ea4-87d5-2ac046602252	2026-12-18 10:25:55.789311+05:30	2026-12-18 10:25:55.789311+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	97d9765c-2a13-4587-b229-52b01aa905dc	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created task Build offline form storage	127.0.0.1
7851db9a-7467-4c71-9f7b-385a8e9f931b	2026-12-18 10:25:55.791904+05:30	2026-12-18 10:25:55.791904+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	f5171365-566e-49c4-9fff-7972be5d3c47	Divya Menon	task.status_changed	task	97d9765c-2a13-4587-b229-52b01aa905dc	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Moved task Build offline form storage from to do to in progress	127.0.0.1
e2cf3da1-961d-40af-8e29-a56f6bc36ccd	2026-12-18 10:25:55.794878+05:30	2026-12-18 10:25:55.794878+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	f5171365-566e-49c4-9fff-7972be5d3c47	Divya Menon	comment.created	comment	d3752192-a5c5-49a6-8e8d-f21debcc5cba	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Commented on Build offline form storage	127.0.0.1
2a6d5335-0970-4c9a-b98f-ea766c3d3fb7	2026-12-18 10:25:55.796292+05:30	2026-12-18 10:25:55.796292+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	ff2982d8-4dab-4673-8463-e875978ce87d	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created task Add photo capture to checklists	127.0.0.1
6ca7e0d0-08ff-4d57-86d3-68f77180f13c	2026-12-18 10:25:55.798292+05:30	2026-12-18 10:25:55.798292+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	b452b962-ef58-45bb-9a16-9ba700190e3c	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created task Tag inspections with site boundaries	127.0.0.1
0b7ab30a-43ad-4574-97b4-5c4d9bef0580	2026-12-18 10:25:55.800282+05:30	2026-12-18 10:25:55.800282+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	Imran Shaikh	task.status_changed	task	b452b962-ef58-45bb-9a16-9ba700190e3c	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Moved task Tag inspections with site boundaries from to do to done	127.0.0.1
d6651bff-50e2-4047-b9dc-a42525b9bab3	2026-12-18 10:25:55.801883+05:30	2026-12-18 10:25:55.801884+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	0a87f4e9-90bf-4f1f-b2aa-f95066a38374	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	Created task Write the supervisor quick guide	127.0.0.1
08ec5549-0ace-4877-b54d-d66dc01e193a	2026-12-18 10:25:55.802965+05:30	2026-12-18 10:25:55.802965+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.created	project	5babe363-f195-49d8-8370-22a89fac4c8c	5babe363-f195-49d8-8370-22a89fac4c8c	Created project Depot Roof Repair	127.0.0.1
2d58f819-4f8b-4c1d-993e-64b68db2d548	2026-12-18 10:25:55.80474+05:30	2026-12-18 10:25:55.80474+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.member_added	project	5babe363-f195-49d8-8370-22a89fac4c8c	5babe363-f195-49d8-8370-22a89fac4c8c	Added Sneha Patil to Depot Roof Repair	127.0.0.1
048d570a-f0ba-47c7-aba1-acd24df9d879	2026-12-18 10:25:55.806805+05:30	2026-12-18 10:25:55.806805+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	5f7bf4c9-ac91-4669-bced-891f743fc68e	5babe363-f195-49d8-8370-22a89fac4c8c	Created task Replace damaged panels	127.0.0.1
36b5899a-ca4f-4f48-a4e7-f922078e7c74	2026-12-18 10:25:55.809253+05:30	2026-12-18 10:25:55.809253+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dd37845d-c300-4340-9ee3-3aa909ee4088	Sneha Patil	task.status_changed	task	5f7bf4c9-ac91-4669-bced-891f743fc68e	5babe363-f195-49d8-8370-22a89fac4c8c	Moved task Replace damaged panels from to do to done	127.0.0.1
4fa6b77e-6750-4ace-9794-eabbae5da196	2026-12-18 10:25:55.810869+05:30	2026-12-18 10:25:55.810869+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	task.created	task	a2084bc7-2b66-447b-a718-b54b3af6f55a	5babe363-f195-49d8-8370-22a89fac4c8c	Created task Final safety inspection	127.0.0.1
9991550d-cc22-4864-a3a9-8a740b393951	2026-12-18 10:25:55.812298+05:30	2026-12-18 10:25:55.812298+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dd37845d-c300-4340-9ee3-3aa909ee4088	Sneha Patil	task.status_changed	task	a2084bc7-2b66-447b-a718-b54b3af6f55a	5babe363-f195-49d8-8370-22a89fac4c8c	Moved task Final safety inspection from to do to done	127.0.0.1
1f7781e2-1ae9-48a8-8fdb-23a8a602fa2a	2026-12-18 10:25:55.815055+05:30	2026-12-18 10:25:55.815055+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	Rohan Kulkarni	project.updated	project	5babe363-f195-49d8-8370-22a89fac4c8c	5babe363-f195-49d8-8370-22a89fac4c8c	Moved project Depot Roof Repair from active to completed	127.0.0.1
83a9b358-2734-462b-9d02-1a1855b7b846	2026-12-18 10:25:55.817109+05:30	2026-12-18 10:25:55.817109+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.created	project	9dfe1590-123b-40f6-8705-08d57e07fad0	9dfe1590-123b-40f6-8705-08d57e07fad0	Created project Solar Canopy Study	127.0.0.1
e05cccd9-13ad-4ab7-931f-0b6e4c0880cd	2026-12-18 10:25:55.818945+05:30	2026-12-18 10:25:55.818945+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.member_added	project	9dfe1590-123b-40f6-8705-08d57e07fad0	9dfe1590-123b-40f6-8705-08d57e07fad0	Added Karthik Iyer to Solar Canopy Study	127.0.0.1
27476c4f-30b2-470b-9a7e-c22d780939b5	2026-12-18 10:25:55.821216+05:30	2026-12-18 10:25:55.821216+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	task.created	task	5edc07d4-fc65-47b9-8deb-d39b74db1752	9dfe1590-123b-40f6-8705-08d57e07fad0	Created task Collect three supplier quotes	127.0.0.1
bbc215c8-70dd-4c22-8c38-b7618debfdc2	2026-12-18 10:25:55.823343+05:30	2026-12-18 10:25:55.823344+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	Priya Nair	project.updated	project	9dfe1590-123b-40f6-8705-08d57e07fad0	9dfe1590-123b-40f6-8705-08d57e07fad0	Moved project Solar Canopy Study from active to planning	127.0.0.1
52d6b430-345d-4a18-8a1c-d04a857d122e	2026-12-18 10:25:56.057143+05:30	2026-12-18 10:25:56.057143+05:30	\N	00000000-0000-0000-0000-000000000000	Platform Admin	tenant.created	tenant	04957dc6-da39-44a6-b549-413607b4f13a	\N	Registered Lakeview Health Systems	
259579f6-e72f-49b9-bb45-e061d5f033b3	2026-12-18 10:25:56.292671+05:30	2026-12-18 10:25:56.292671+05:30	04957dc6-da39-44a6-b549-413607b4f13a	36fcdb20-6b37-4b7d-967b-639a6ce6f08f	Daniel Okafor	user.login	user	36fcdb20-6b37-4b7d-967b-639a6ce6f08f	\N	Daniel Okafor signed in	127.0.0.1
1c8cf482-07b5-427f-b354-f8603bd9d6b4	2026-12-18 10:25:56.530077+05:30	2026-12-18 10:25:56.530077+05:30	04957dc6-da39-44a6-b549-413607b4f13a	36fcdb20-6b37-4b7d-967b-639a6ce6f08f	Daniel Okafor	user.created	user	a80df25d-42fd-48a4-832a-c2857e179a39	\N	Added Maria Santos as project manager	127.0.0.1
af5bb5d8-874e-4958-a36d-62cde77c7505	2026-12-18 10:25:56.765192+05:30	2026-12-18 10:25:56.765192+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	user.login	user	a80df25d-42fd-48a4-832a-c2857e179a39	\N	Maria Santos signed in	127.0.0.1
fa7e144a-5834-47e6-9696-6a30f1ff23b8	2026-12-18 10:25:56.997767+05:30	2026-12-18 10:25:56.997768+05:30	04957dc6-da39-44a6-b549-413607b4f13a	36fcdb20-6b37-4b7d-967b-639a6ce6f08f	Daniel Okafor	user.created	user	a0011bbe-cbe0-4078-97cf-bbc106e1d893	\N	Added Tom Becker as team member	127.0.0.1
f84ff7ac-0346-460d-af72-3c8d697f5b34	2026-12-18 10:25:57.221576+05:30	2026-12-18 10:25:57.221576+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a0011bbe-cbe0-4078-97cf-bbc106e1d893	Tom Becker	user.login	user	a0011bbe-cbe0-4078-97cf-bbc106e1d893	\N	Tom Becker signed in	127.0.0.1
7849b43c-1726-4542-a1ad-fcc6f9e3b6e6	2026-12-18 10:25:57.444383+05:30	2026-12-18 10:25:57.444383+05:30	04957dc6-da39-44a6-b549-413607b4f13a	36fcdb20-6b37-4b7d-967b-639a6ce6f08f	Daniel Okafor	user.created	user	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	\N	Added Grace Lin as team member	127.0.0.1
9130e7e3-bd12-4b9d-8314-4b0d516c0870	2026-12-18 10:25:57.674281+05:30	2026-12-18 10:25:57.674281+05:30	04957dc6-da39-44a6-b549-413607b4f13a	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	Grace Lin	user.login	user	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	\N	Grace Lin signed in	127.0.0.1
f5e98f59-a751-4833-b311-bb61061c1e94	2026-12-18 10:25:57.67662+05:30	2026-12-18 10:25:57.67662+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	project.created	project	33560420-1d40-4321-ae70-2c51c33ecc9c	33560420-1d40-4321-ae70-2c51c33ecc9c	Created project Patient Portal Upgrade	127.0.0.1
8c3ce43a-a551-42d7-b1ab-56d514bfa92e	2026-12-18 10:25:57.679179+05:30	2026-12-18 10:25:57.679179+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	project.member_added	project	33560420-1d40-4321-ae70-2c51c33ecc9c	33560420-1d40-4321-ae70-2c51c33ecc9c	Added Tom Becker to Patient Portal Upgrade	127.0.0.1
f2eb1fbb-8958-4d41-8535-f21f1ab88eac	2026-12-18 10:25:57.682354+05:30	2026-12-18 10:25:57.682354+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	project.member_added	project	33560420-1d40-4321-ae70-2c51c33ecc9c	33560420-1d40-4321-ae70-2c51c33ecc9c	Added Grace Lin to Patient Portal Upgrade	127.0.0.1
efa65ab8-a15d-47bc-9892-e56ad8e32390	2026-12-18 10:25:57.686208+05:30	2026-12-18 10:25:57.686208+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	task.created	task	e3c81cea-268b-4f9e-a71e-e2ec5fc2c4e0	33560420-1d40-4321-ae70-2c51c33ecc9c	Created task Document the current booking flow	127.0.0.1
73989f7c-403a-46dd-afec-e222e857ac64	2026-12-18 10:25:57.688776+05:30	2026-12-18 10:25:57.688776+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a0011bbe-cbe0-4078-97cf-bbc106e1d893	Tom Becker	task.status_changed	task	e3c81cea-268b-4f9e-a71e-e2ec5fc2c4e0	33560420-1d40-4321-ae70-2c51c33ecc9c	Moved task Document the current booking flow from to do to done	127.0.0.1
5f1f0b15-a97d-4392-99dd-fe795c55e87f	2026-12-18 10:25:57.690903+05:30	2026-12-18 10:25:57.690904+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	task.created	task	78bfadc7-56e5-4192-bd06-72f742e7492e	33560420-1d40-4321-ae70-2c51c33ecc9c	Created task Review access rules for test results	127.0.0.1
268f4942-5037-4845-8efa-57d110f4d042	2026-12-18 10:25:57.693207+05:30	2026-12-18 10:25:57.693207+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a0011bbe-cbe0-4078-97cf-bbc106e1d893	Tom Becker	task.status_changed	task	78bfadc7-56e5-4192-bd06-72f742e7492e	33560420-1d40-4321-ae70-2c51c33ecc9c	Moved task Review access rules for test results from to do to in progress	127.0.0.1
079ac25b-3a98-4923-b526-5b28f3752ffa	2026-12-18 10:25:57.695726+05:30	2026-12-18 10:25:57.695726+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a0011bbe-cbe0-4078-97cf-bbc106e1d893	Tom Becker	comment.created	comment	e29191a4-c021-4548-97ff-40c49fa5c245	33560420-1d40-4321-ae70-2c51c33ecc9c	Commented on Review access rules for test results	127.0.0.1
a9caeda5-be29-4e64-81f1-cbf921058d89	2026-12-18 10:25:57.699478+05:30	2026-12-18 10:25:57.699478+05:30	04957dc6-da39-44a6-b549-413607b4f13a	a80df25d-42fd-48a4-832a-c2857e179a39	Maria Santos	task.created	task	39e760d3-fce4-4735-90d2-2e98daba4c28	33560420-1d40-4321-ae70-2c51c33ecc9c	Created task Prepare training for front desk staff	127.0.0.1
de3473c6-65a7-4963-a117-04c81c42a96f	2026-12-18 10:25:57.922077+05:30	2026-12-18 10:25:57.922077+05:30	\N	00000000-0000-0000-0000-000000000000	Platform Admin	tenant.created	tenant	8830236a-8d8a-4d2f-ae67-d3c00e60ea48	\N	Registered Kestrel Logistics	
9b6217c2-8ac5-4546-84ad-643fb22eaad5	2026-12-18 10:25:58.14914+05:30	2026-12-18 10:25:58.14914+05:30	8830236a-8d8a-4d2f-ae67-d3c00e60ea48	c34fe763-d1e2-426b-af0e-773d05f90de6	Hannah Weber	user.login	user	c34fe763-d1e2-426b-af0e-773d05f90de6	\N	Hannah Weber signed in	127.0.0.1
ee72d02e-0795-4b92-bd25-06eed14cf540	2026-12-18 10:25:58.151467+05:30	2026-12-18 10:25:58.151467+05:30	\N	00000000-0000-0000-0000-000000000000	Platform Admin	tenant.deactivated	tenant	8830236a-8d8a-4d2f-ae67-d3c00e60ea48	\N	Deactivated Kestrel Logistics	
\.


--
-- Data for Name: comments; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.comments (id, created_at, updated_at, tenant_id, body, author_id, task_id) FROM stdin;
5a4d38d8-7986-4c67-acb0-33782d993e76	2026-12-18 10:25:55.727081+05:30	2026-12-18 10:25:55.727081+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Survey data is complete. Point cloud is on the shared drive.	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	fa494f84-bee1-45cc-8f87-4a80c27a0154
829c7048-9788-4fad-8360-0e5c7bd30928	2026-12-18 10:25:55.738673+05:30	2026-12-18 10:25:55.738673+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Calculations use the revised crowd loading. Ready for your review.	491f53dc-9f79-4149-983c-a29648909333	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
f65d2aa3-2384-42e4-ab0a-f0fc56fc01fa	2026-12-18 10:25:55.748284+05:30	2026-12-18 10:25:55.748284+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Thanks. Please add the seismic case before we submit.	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
8144adfa-82ae-477a-9a64-d3a7ea254bb5	2026-12-18 10:25:55.755429+05:30	2026-12-18 10:25:55.755429+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Waiting for the updated water levels before I can finish sheet 4.	491f53dc-9f79-4149-983c-a29648909333	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c
69591f15-fa8a-4a3e-a4e5-e1911f6c89a0	2026-12-18 10:25:55.762039+05:30	2026-12-18 10:25:55.762039+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	The port office wants a signed traffic plan first.	dd37845d-c300-4340-9ee3-3aa909ee4088	71558612-e77b-4a1e-af75-d668a03a8bd8
d3752192-a5c5-49a6-8e8d-f21debcc5cba	2026-12-18 10:25:55.794106+05:30	2026-12-18 10:25:55.794106+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Forms now save locally. Sync conflicts are next.	f5171365-566e-49c4-9fff-7972be5d3c47	97d9765c-2a13-4587-b229-52b01aa905dc
e29191a4-c021-4548-97ff-40c49fa5c245	2026-12-18 10:25:57.695036+05:30	2026-12-18 10:25:57.695036+05:30	04957dc6-da39-44a6-b549-413607b4f13a	Two clinics use different rules. I am comparing them now.	a0011bbe-cbe0-4078-97cf-bbc106e1d893	78bfadc7-56e5-4192-bd06-72f742e7492e
\.


--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.notifications (id, created_at, updated_at, tenant_id, kind, message, read_at, user_id, project_id, task_id) FROM stdin;
e0787b25-0179-4ed1-8256-38429c362093	2026-12-18 10:25:55.706543+05:30	2026-12-18 10:25:55.706543+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Rohan Kulkarni added you to Riverside Metro Station	\N	491f53dc-9f79-4149-983c-a29648909333	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	\N
72d5c8f1-5bf6-4c3a-b02a-df3137f4bfd1	2026-12-18 10:25:55.71067+05:30	2026-12-18 10:25:55.71067+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Rohan Kulkarni added you to Riverside Metro Station	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	\N
b9f66584-496e-427b-bd86-499d022b0df6	2026-12-18 10:25:55.714896+05:30	2026-12-18 10:25:55.714896+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Rohan Kulkarni added you to Riverside Metro Station	\N	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	\N
ffa7022d-b266-4609-b69a-232e48397db1	2026-12-18 10:25:55.718749+05:30	2026-12-18 10:25:55.718749+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Survey the east embankment” in Riverside Metro Station	\N	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	fa494f84-bee1-45cc-8f87-4a80c27a0154
15c21f3e-bca9-4470-8164-2a6c7091819c	2026-12-18 10:25:55.723408+05:30	2026-12-18 10:25:55.723408+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Imran Shaikh moved “Survey the east embankment” to done	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	fa494f84-bee1-45cc-8f87-4a80c27a0154
2e86d4a2-cf3c-4c18-bd36-de5d08435547	2026-12-18 10:25:55.728319+05:30	2026-12-18 10:25:55.728319+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Imran Shaikh commented on “Survey the east embankment”	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	fa494f84-bee1-45cc-8f87-4a80c27a0154
888c5638-ed5f-4ba6-a741-c7dc14d38c68	2026-12-18 10:25:55.73271+05:30	2026-12-18 10:25:55.732711+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Finalise platform load calculations” in Riverside Metro Station	\N	491f53dc-9f79-4149-983c-a29648909333	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
f0d08983-1872-4ecb-8379-8e77a5127998	2026-12-18 10:25:55.735913+05:30	2026-12-18 10:25:55.735913+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Karthik Iyer moved “Finalise platform load calculations” to in review	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
7cdb1581-1c7b-4652-8b9b-09552714193d	2026-12-18 10:25:55.739314+05:30	2026-12-18 10:25:55.739314+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Karthik Iyer commented on “Finalise platform load calculations”	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
32cb837c-f7fc-433b-b245-987632a19831	2026-12-18 10:25:55.745162+05:30	2026-12-18 10:25:55.745162+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	attachment	Karthik Iyer uploaded review-notes.txt to “Finalise platform load calculations”	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
594c4533-ac7a-4c5e-8fae-efd2ef8ad4c6	2026-12-18 10:25:55.748976+05:30	2026-12-18 10:25:55.748976+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Rohan Kulkarni commented on “Finalise platform load calculations”	\N	491f53dc-9f79-4149-983c-a29648909333	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2ec4f02b-aea5-4d18-8c07-3a356a240f9d
509ba8aa-9a63-4ceb-9640-0052cd90d7a9	2026-12-18 10:25:55.751049+05:30	2026-12-18 10:25:55.751049+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Submit flood barrier drawings” in Riverside Metro Station	\N	491f53dc-9f79-4149-983c-a29648909333	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c
4c8e31e3-7e41-42bc-931a-047908f4728b	2026-12-18 10:25:55.753345+05:30	2026-12-18 10:25:55.753345+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Karthik Iyer moved “Submit flood barrier drawings” to in progress	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c
7da16722-5da2-4483-99d9-b4a227dec071	2026-12-18 10:25:55.756081+05:30	2026-12-18 10:25:55.756081+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Karthik Iyer commented on “Submit flood barrier drawings”	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c
65a44d96-0f3a-4ade-a003-a0c16c6c8031	2026-12-18 10:25:55.757787+05:30	2026-12-18 10:25:55.757787+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Agree site access with the port office” in Riverside Metro Station	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	71558612-e77b-4a1e-af75-d668a03a8bd8
feaddca6-64a6-410d-b177-9c18521ca172	2026-12-18 10:25:55.760293+05:30	2026-12-18 10:25:55.760293+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Sneha Patil moved “Agree site access with the port office” to blocked	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	71558612-e77b-4a1e-af75-d668a03a8bd8
8ee03d63-147a-4d95-b9bd-9a046c676b4a	2026-12-18 10:25:55.762477+05:30	2026-12-18 10:25:55.762477+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Sneha Patil commented on “Agree site access with the port office”	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	71558612-e77b-4a1e-af75-d668a03a8bd8
c2bcd2c7-2be4-43dd-ad70-698951ff1dfb	2026-12-18 10:25:55.764205+05:30	2026-12-18 10:25:55.764205+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Plan the night-shift schedule” in Riverside Metro Station	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	91d69413-54f1-48bd-bf90-46a854567a74
ce8d205f-d44a-4d98-9b29-c48dc8e24f9a	2026-12-18 10:25:55.766899+05:30	2026-12-18 10:25:55.766899+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Map underground utilities” in Riverside Metro Station	\N	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	e9554f64-ab84-4df6-8dfb-ca15982bb2b3
9d42bc5a-1090-40c4-bec1-3b420c8ca526	2026-12-18 10:25:55.769526+05:30	2026-12-18 10:25:55.769526+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Imran Shaikh moved “Map underground utilities” to in progress	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	e9554f64-ab84-4df6-8dfb-ca15982bb2b3
b0816bd7-caac-4773-9a8c-ee704d2ffc02	2026-12-18 10:25:55.77707+05:30	2026-12-18 10:25:55.777071+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Priya Nair added you to Field Inspection App	\N	f5171365-566e-49c4-9fff-7972be5d3c47	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	\N
c881c8da-11ae-4255-b406-01785163d3c4	2026-12-18 10:25:55.779996+05:30	2026-12-18 10:25:55.779996+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Priya Nair added you to Field Inspection App	\N	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	\N
33d57cc3-3ce7-4917-8212-6bed2ecba06f	2026-12-18 10:25:55.783324+05:30	2026-12-18 10:25:55.783324+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Priya Nair assigned you “Interview site supervisors” in Field Inspection App	\N	f5171365-566e-49c4-9fff-7972be5d3c47	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	04f9721e-c665-46fe-97c8-bb5586493e97
47f60001-faa2-47f3-b6d9-54e443507357	2026-12-18 10:25:55.786731+05:30	2026-12-18 10:25:55.786731+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Divya Menon moved “Interview site supervisors” to done	\N	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	04f9721e-c665-46fe-97c8-bb5586493e97
5fbd1f71-4ad5-46fc-a0e8-c8111b223bbd	2026-12-18 10:25:55.7891+05:30	2026-12-18 10:25:55.789101+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Priya Nair assigned you “Build offline form storage” in Field Inspection App	\N	f5171365-566e-49c4-9fff-7972be5d3c47	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	97d9765c-2a13-4587-b229-52b01aa905dc
508fe4af-b3c3-4050-b87c-701d0f1da60c	2026-12-18 10:25:55.791673+05:30	2026-12-18 10:25:55.791673+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Divya Menon moved “Build offline form storage” to in progress	\N	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	97d9765c-2a13-4587-b229-52b01aa905dc
ad9cfb65-74d5-49e9-9403-787702884e49	2026-12-18 10:25:55.79469+05:30	2026-12-18 10:25:55.794691+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	comment	Divya Menon commented on “Build offline form storage”	\N	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	97d9765c-2a13-4587-b229-52b01aa905dc
aadee8b4-b162-4d85-86a8-607c08159337	2026-12-18 10:25:55.796152+05:30	2026-12-18 10:25:55.796153+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Priya Nair assigned you “Add photo capture to checklists” in Field Inspection App	\N	f5171365-566e-49c4-9fff-7972be5d3c47	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	ff2982d8-4dab-4673-8463-e875978ce87d
60f081d5-b390-4a15-ab38-480c0a5b0574	2026-12-18 10:25:55.798062+05:30	2026-12-18 10:25:55.798063+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Priya Nair assigned you “Tag inspections with site boundaries” in Field Inspection App	\N	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	b452b962-ef58-45bb-9a16-9ba700190e3c
fe5cedb2-b21a-4c3b-af14-e1ef53b1df7b	2026-12-18 10:25:55.800069+05:30	2026-12-18 10:25:55.80007+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Imran Shaikh moved “Tag inspections with site boundaries” to done	\N	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	b452b962-ef58-45bb-9a16-9ba700190e3c
a5979440-b171-4361-8835-3bf305991533	2026-12-18 10:25:55.804523+05:30	2026-12-18 10:25:55.804523+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Rohan Kulkarni added you to Depot Roof Repair	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	5babe363-f195-49d8-8370-22a89fac4c8c	\N
6a666846-06b4-4b7e-aca5-c6fa77c0fb16	2026-12-18 10:25:55.806626+05:30	2026-12-18 10:25:55.806626+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Replace damaged panels” in Depot Roof Repair	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	5babe363-f195-49d8-8370-22a89fac4c8c	5f7bf4c9-ac91-4669-bced-891f743fc68e
252f6027-f4fe-418e-8612-9255f5c2855b	2026-12-18 10:25:55.809131+05:30	2026-12-18 10:25:55.809131+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Sneha Patil moved “Replace damaged panels” to done	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	5babe363-f195-49d8-8370-22a89fac4c8c	5f7bf4c9-ac91-4669-bced-891f743fc68e
7633fed3-b5be-4da1-b381-20cee9d25fbc	2026-12-18 10:25:55.810717+05:30	2026-12-18 10:25:55.810717+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Rohan Kulkarni assigned you “Final safety inspection” in Depot Roof Repair	\N	dd37845d-c300-4340-9ee3-3aa909ee4088	5babe363-f195-49d8-8370-22a89fac4c8c	a2084bc7-2b66-447b-a718-b54b3af6f55a
49707647-94ef-4e59-955f-c4572db8d803	2026-12-18 10:25:55.812063+05:30	2026-12-18 10:25:55.812063+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_status	Sneha Patil moved “Final safety inspection” to done	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	5babe363-f195-49d8-8370-22a89fac4c8c	a2084bc7-2b66-447b-a718-b54b3af6f55a
5db149f1-98b9-4a4a-9dfa-3716221e8c98	2026-12-18 10:25:55.818731+05:30	2026-12-18 10:25:55.818731+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	project_member	Priya Nair added you to Solar Canopy Study	\N	491f53dc-9f79-4149-983c-a29648909333	9dfe1590-123b-40f6-8705-08d57e07fad0	\N
970bf2f8-b4cd-47d2-93a8-2fc31ad2d4ae	2026-12-18 10:25:55.821039+05:30	2026-12-18 10:25:55.82104+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	task_assigned	Priya Nair assigned you “Collect three supplier quotes” in Solar Canopy Study	\N	491f53dc-9f79-4149-983c-a29648909333	9dfe1590-123b-40f6-8705-08d57e07fad0	5edc07d4-fc65-47b9-8deb-d39b74db1752
8e8b8697-0a61-45e9-8457-a1dfbafb6950	2026-12-18 10:25:57.678953+05:30	2026-12-18 10:25:57.678953+05:30	04957dc6-da39-44a6-b549-413607b4f13a	project_member	Maria Santos added you to Patient Portal Upgrade	\N	a0011bbe-cbe0-4078-97cf-bbc106e1d893	33560420-1d40-4321-ae70-2c51c33ecc9c	\N
39a6a9f0-b33a-498e-ab6d-1acb55a7f74f	2026-12-18 10:25:57.681745+05:30	2026-12-18 10:25:57.681745+05:30	04957dc6-da39-44a6-b549-413607b4f13a	project_member	Maria Santos added you to Patient Portal Upgrade	\N	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	33560420-1d40-4321-ae70-2c51c33ecc9c	\N
efb60547-321a-4f3b-bfe1-50275b845348	2026-12-18 10:25:57.685988+05:30	2026-12-18 10:25:57.685988+05:30	04957dc6-da39-44a6-b549-413607b4f13a	task_assigned	Maria Santos assigned you “Document the current booking flow” in Patient Portal Upgrade	\N	a0011bbe-cbe0-4078-97cf-bbc106e1d893	33560420-1d40-4321-ae70-2c51c33ecc9c	e3c81cea-268b-4f9e-a71e-e2ec5fc2c4e0
7a651149-81e5-4424-ae5b-579a1cc00332	2026-12-18 10:25:57.688506+05:30	2026-12-18 10:25:57.688507+05:30	04957dc6-da39-44a6-b549-413607b4f13a	task_status	Tom Becker moved “Document the current booking flow” to done	\N	a80df25d-42fd-48a4-832a-c2857e179a39	33560420-1d40-4321-ae70-2c51c33ecc9c	e3c81cea-268b-4f9e-a71e-e2ec5fc2c4e0
fc910f1e-f121-4083-b121-c7e5b57f25ea	2026-12-18 10:25:57.690714+05:30	2026-12-18 10:25:57.690715+05:30	04957dc6-da39-44a6-b549-413607b4f13a	task_assigned	Maria Santos assigned you “Review access rules for test results” in Patient Portal Upgrade	\N	a0011bbe-cbe0-4078-97cf-bbc106e1d893	33560420-1d40-4321-ae70-2c51c33ecc9c	78bfadc7-56e5-4192-bd06-72f742e7492e
cd356319-2798-4653-bfa7-97bd35927148	2026-12-18 10:25:57.693018+05:30	2026-12-18 10:25:57.693018+05:30	04957dc6-da39-44a6-b549-413607b4f13a	task_status	Tom Becker moved “Review access rules for test results” to in progress	\N	a80df25d-42fd-48a4-832a-c2857e179a39	33560420-1d40-4321-ae70-2c51c33ecc9c	78bfadc7-56e5-4192-bd06-72f742e7492e
4c95bb8e-c5d2-4631-a487-179d3226ced2	2026-12-18 10:25:57.695528+05:30	2026-12-18 10:25:57.695528+05:30	04957dc6-da39-44a6-b549-413607b4f13a	comment	Tom Becker commented on “Review access rules for test results”	\N	a80df25d-42fd-48a4-832a-c2857e179a39	33560420-1d40-4321-ae70-2c51c33ecc9c	78bfadc7-56e5-4192-bd06-72f742e7492e
b34e7c99-a37e-4d68-87e7-2933da1c4e2f	2026-12-18 10:25:57.6993+05:30	2026-12-18 10:25:57.6993+05:30	04957dc6-da39-44a6-b549-413607b4f13a	task_assigned	Maria Santos assigned you “Prepare training for front desk staff” in Patient Portal Upgrade	\N	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	33560420-1d40-4321-ae70-2c51c33ecc9c	39e760d3-fce4-4735-90d2-2e98daba4c28
\.


--
-- Data for Name: platform_settings; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.platform_settings (id, created_at, updated_at, key, value) FROM stdin;
\.


--
-- Data for Name: project_members; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.project_members (id, created_at, updated_at, tenant_id, project_id, user_id) FROM stdin;
c8463ecc-3a39-44a0-9c5d-109cf03cbed7	2026-12-18 10:25:55.705682+05:30	2026-12-18 10:25:55.705682+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	491f53dc-9f79-4149-983c-a29648909333
08fea810-668c-41f6-9efd-eb79b9710713	2026-12-18 10:25:55.710351+05:30	2026-12-18 10:25:55.710351+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	dd37845d-c300-4340-9ee3-3aa909ee4088
40d6c3a4-b431-4d50-b172-4fb86c7e0d47	2026-12-18 10:25:55.714544+05:30	2026-12-18 10:25:55.714545+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	7cec8305-0d0e-4b67-aca6-55e9e40bc05b
ccabe095-795c-4d43-825b-7c8249eac156	2026-12-18 10:25:55.776833+05:30	2026-12-18 10:25:55.776834+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	f5171365-566e-49c4-9fff-7972be5d3c47
ecf8ec83-dc9d-4874-b6bb-626158ffabb6	2026-12-18 10:25:55.779714+05:30	2026-12-18 10:25:55.779714+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	7cec8305-0d0e-4b67-aca6-55e9e40bc05b
017a3758-e785-4215-9264-eaa80cd8d0f2	2026-12-18 10:25:55.804085+05:30	2026-12-18 10:25:55.804085+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	5babe363-f195-49d8-8370-22a89fac4c8c	dd37845d-c300-4340-9ee3-3aa909ee4088
9167dda4-de92-4f9b-89a8-11e616a659e3	2026-12-18 10:25:55.818553+05:30	2026-12-18 10:25:55.818553+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	9dfe1590-123b-40f6-8705-08d57e07fad0	491f53dc-9f79-4149-983c-a29648909333
fcabce83-c7ce-4ad2-aba6-e3d054f3fa3e	2026-12-18 10:25:57.678715+05:30	2026-12-18 10:25:57.678715+05:30	04957dc6-da39-44a6-b549-413607b4f13a	33560420-1d40-4321-ae70-2c51c33ecc9c	a0011bbe-cbe0-4078-97cf-bbc106e1d893
801ec452-6889-4ab4-aa0e-7eeab77d8eb1	2026-12-18 10:25:57.681525+05:30	2026-12-18 10:25:57.681525+05:30	04957dc6-da39-44a6-b549-413607b4f13a	33560420-1d40-4321-ae70-2c51c33ecc9c	75d5ba5b-b595-4d90-88b6-dee25b2e6c37
\.


--
-- Data for Name: projects; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.projects (id, created_at, updated_at, tenant_id, name, code, description, status, priority, start_date, end_date, manager_id, created_by) FROM stdin;
afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	2026-12-18 10:25:55.699735+05:30	2026-12-18 10:25:55.699735+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Riverside Metro Station	METRO	Design and site preparation for the new riverside station, including the flood barrier and passenger access.	active	critical	2026-11-03	2027-02-16	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	2026-12-18 10:25:55.774602+05:30	2026-12-18 10:25:55.774602+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Field Inspection App	FIELD	Mobile checklist that replaces paper inspection forms on all sites.	active	high	2026-11-18	2027-01-17	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
5babe363-f195-49d8-8370-22a89fac4c8c	2026-12-18 10:25:55.802677+05:30	2026-12-18 10:25:55.814344+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Depot Roof Repair	ROOF	Repair of storm damage at the northern depot.	completed	medium	2026-09-19	2026-12-03	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
9dfe1590-123b-40f6-8705-08d57e07fad0	2026-12-18 10:25:55.816783+05:30	2026-12-18 10:25:55.822968+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Solar Canopy Study	SOLAR	Feasibility of solar canopies over the staff car parks.	planning	low	2026-12-28	2027-03-28	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
33560420-1d40-4321-ae70-2c51c33ecc9c	2026-12-18 10:25:57.676061+05:30	2026-12-18 10:25:57.676061+05:30	04957dc6-da39-44a6-b549-413607b4f13a	Patient Portal Upgrade	PORTAL	Move appointment booking and test results to the new portal.	active	high	2026-11-28	2027-02-26	a80df25d-42fd-48a4-832a-c2857e179a39	a80df25d-42fd-48a4-832a-c2857e179a39
\.


--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.role_permissions (id, created_at, updated_at, tenant_id, role, permission, allowed) FROM stdin;
\.


--
-- Data for Name: schema_migrations; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.schema_migrations (version, applied_at) FROM stdin;
0001_init	2026-12-18 10:25:52.220906+05:30
0002_tenant_integrity	2026-12-18 10:25:52.249029+05:30
\.


--
-- Data for Name: support_grants; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.support_grants (id, created_at, updated_at, tenant_id, reason, expires_at, revoked_at, granted_by) FROM stdin;
\.


--
-- Data for Name: tasks; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.tasks (id, created_at, updated_at, tenant_id, title, description, status, priority, due_date, completed_at, project_id, assignee_id, created_by) FROM stdin;
fa494f84-bee1-45cc-8f87-4a80c27a0154	2026-12-18 10:25:55.717963+05:30	2026-12-18 10:25:55.722573+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Survey the east embankment	Full topographic survey from the bridge to the pump house.	done	high	2026-11-28	2026-12-18 10:25:55.72257+05:30	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
2ec4f02b-aea5-4d18-8c07-3a356a240f9d	2026-12-18 10:25:55.732233+05:30	2026-12-18 10:25:55.735352+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Finalise platform load calculations	Include the revised crowd loading from the transit authority.	in_review	critical	2026-12-21	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	491f53dc-9f79-4149-983c-a29648909333	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
9c442a83-54cf-4a71-8b35-1eb4ae9eeb7c	2026-12-18 10:25:55.750603+05:30	2026-12-18 10:25:55.752903+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Submit flood barrier drawings	The drawings go to the water board for approval.	in_progress	critical	2026-12-14	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	491f53dc-9f79-4149-983c-a29648909333	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
71558612-e77b-4a1e-af75-d668a03a8bd8	2026-12-18 10:25:55.757417+05:30	2026-12-18 10:25:55.75979+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Agree site access with the port office	Trucks need access from 06:00 on weekdays.	blocked	high	2026-12-16	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	dd37845d-c300-4340-9ee3-3aa909ee4088	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
91d69413-54f1-48bd-bf90-46a854567a74	2026-12-18 10:25:55.763798+05:30	2026-12-18 10:25:55.763799+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Plan the night-shift schedule		todo	medium	2026-12-30	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	dd37845d-c300-4340-9ee3-3aa909ee4088	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
e9554f64-ab84-4df6-8dfb-ca15982bb2b3	2026-12-18 10:25:55.766425+05:30	2026-12-18 10:25:55.769093+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Map underground utilities	Gas, water and fibre within 40 m of the station box.	in_progress	high	2026-12-24	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
b8dbd386-6a5f-451b-903f-1dd40f9cb231	2026-12-18 10:25:55.772652+05:30	2026-12-18 10:25:55.772652+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Order temporary lighting		todo	low	2027-01-07	\N	afcfd4c1-cd99-4ca6-a754-a3acd4695f5a	\N	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
04f9721e-c665-46fe-97c8-bb5586493e97	2026-12-18 10:25:55.782997+05:30	2026-12-18 10:25:55.786254+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Interview site supervisors	Five interviews across three sites.	done	medium	2026-11-30	2026-12-18 10:25:55.786254+05:30	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	f5171365-566e-49c4-9fff-7972be5d3c47	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
97d9765c-2a13-4587-b229-52b01aa905dc	2026-12-18 10:25:55.788839+05:30	2026-12-18 10:25:55.791214+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Build offline form storage	Inspections must survive a day without a connection.	in_progress	high	2026-12-23	\N	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	f5171365-566e-49c4-9fff-7972be5d3c47	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
ff2982d8-4dab-4673-8463-e875978ce87d	2026-12-18 10:25:55.795973+05:30	2026-12-18 10:25:55.795973+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Add photo capture to checklists		todo	medium	2026-12-29	\N	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	f5171365-566e-49c4-9fff-7972be5d3c47	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
b452b962-ef58-45bb-9a16-9ba700190e3c	2026-12-18 10:25:55.797839+05:30	2026-12-18 10:25:55.799778+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Tag inspections with site boundaries		done	medium	2026-12-12	2026-12-18 10:25:55.799778+05:30	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	7cec8305-0d0e-4b67-aca6-55e9e40bc05b	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
0a87f4e9-90bf-4f1f-b2aa-f95066a38374	2026-12-18 10:25:55.80172+05:30	2026-12-18 10:25:55.80172+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Write the supervisor quick guide	One page, with screenshots.	todo	low	2027-01-12	\N	e4a5a741-44ae-436a-a3e7-fc46f5d72ca5	\N	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
5f7bf4c9-ac91-4669-bced-891f743fc68e	2026-12-18 10:25:55.806438+05:30	2026-12-18 10:25:55.808933+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Replace damaged panels		done	high	2026-11-08	2026-12-18 10:25:55.808933+05:30	5babe363-f195-49d8-8370-22a89fac4c8c	dd37845d-c300-4340-9ee3-3aa909ee4088	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
a2084bc7-2b66-447b-a718-b54b3af6f55a	2026-12-18 10:25:55.810563+05:30	2026-12-18 10:25:55.811799+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Final safety inspection		done	high	2026-12-02	2026-12-18 10:25:55.811798+05:30	5babe363-f195-49d8-8370-22a89fac4c8c	dd37845d-c300-4340-9ee3-3aa909ee4088	d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040
5edc07d4-fc65-47b9-8deb-d39b74db1752	2026-12-18 10:25:55.820795+05:30	2026-12-18 10:25:55.820795+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c	Collect three supplier quotes		todo	medium	2027-01-05	\N	9dfe1590-123b-40f6-8705-08d57e07fad0	491f53dc-9f79-4149-983c-a29648909333	dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879
e3c81cea-268b-4f9e-a71e-e2ec5fc2c4e0	2026-12-18 10:25:57.685725+05:30	2026-12-18 10:25:57.688114+05:30	04957dc6-da39-44a6-b549-413607b4f13a	Document the current booking flow		done	medium	2026-12-08	2026-12-18 10:25:57.688113+05:30	33560420-1d40-4321-ae70-2c51c33ecc9c	a0011bbe-cbe0-4078-97cf-bbc106e1d893	a80df25d-42fd-48a4-832a-c2857e179a39
78bfadc7-56e5-4192-bd06-72f742e7492e	2026-12-18 10:25:57.690454+05:30	2026-12-18 10:25:57.692675+05:30	04957dc6-da39-44a6-b549-413607b4f13a	Review access rules for test results		in_progress	critical	2026-12-17	\N	33560420-1d40-4321-ae70-2c51c33ecc9c	a0011bbe-cbe0-4078-97cf-bbc106e1d893	a80df25d-42fd-48a4-832a-c2857e179a39
39e760d3-fce4-4735-90d2-2e98daba4c28	2026-12-18 10:25:57.699038+05:30	2026-12-18 10:25:57.699038+05:30	04957dc6-da39-44a6-b549-413607b4f13a	Prepare training for front desk staff		todo	medium	2027-01-01	\N	33560420-1d40-4321-ae70-2c51c33ecc9c	75d5ba5b-b595-4d90-88b6-dee25b2e6c37	a80df25d-42fd-48a4-832a-c2857e179a39
\.


--
-- Data for Name: tenants; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.tenants (id, created_at, updated_at, name, slug, contact_name, contact_email, contact_phone, address, website, status) FROM stdin;
19b0ad14-175b-4772-92c5-b2b6ddfbac6c	2026-12-18 10:25:52.706597+05:30	2026-12-18 10:25:52.706597+05:30	Meridian Infrastructure	meridian-infrastructure	Anita Deshmukh	office@meridian.test	+91 20 5550 1200	14 Canal Road, Pune 411001	https://meridian.test	active
04957dc6-da39-44a6-b549-413607b4f13a	2026-12-18 10:25:56.056639+05:30	2026-12-18 10:25:56.05664+05:30	Lakeview Health Systems	lakeview-health-systems	Daniel Okafor	admin@lakeview.test	+1 312 555 0148	220 Harbor Street, Chicago, IL	https://lakeview.test	active
8830236a-8d8a-4d2f-ae67-d3c00e60ea48	2026-12-18 10:25:57.921452+05:30	2026-12-18 10:25:58.150221+05:30	Kestrel Logistics	kestrel-logistics	Hannah Weber	contact@kestrel.test	+49 40 555 0190	Speicherweg 8, Hamburg		inactive
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--

COPY public.users (id, created_at, updated_at, name, email, password_hash, role, job_title, phone, active, last_login_at, tenant_id) FROM stdin;
c45de539-1386-49e3-8e1e-baf903601670	2026-12-18 10:25:52.483136+05:30	2026-12-18 10:25:52.483137+05:30	Platform Admin	admin@projectsphere.test	$2a$12$5yBuGDdhHgD1d.GXhlgkcOII/kJS94rmD/Cgv4lrA//E/vwaS2Z1q	super_admin			t	\N	\N
db12c9e2-6707-42ce-97a5-5bb84ba59f5e	2026-12-18 10:25:52.707013+05:30	2026-12-18 10:25:52.938452+05:30	Anita Deshmukh	anita@meridian.test	$2a$12$.i.dLuYDeU6vvnQTcVBohuvL.5JZRqHVaWNkSXVvfLd3e9OiKORHW	org_admin			t	2026-12-18 10:25:52.938451+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
d90a971e-1ff2-4e0c-8b2d-5d8bfcc4b040	2026-12-18 10:25:53.16803+05:30	2026-12-18 10:25:53.393192+05:30	Rohan Kulkarni	rohan@meridian.test	$2a$12$2GSn97k25IX0pwlDlcFSd.jlrqmSYo2CQbFleIQ0YRSnTNb3NC69u	project_manager	Senior project manager		t	2026-12-18 10:25:53.393191+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
dbfbcf5f-dbc5-4d8f-81f0-91e5264ee879	2026-12-18 10:25:53.617712+05:30	2026-12-18 10:25:53.84237+05:30	Priya Nair	priya@meridian.test	$2a$12$W/Zz6cNq51wgOuGDomEtnuxk9zSRAENROineyiViXU5YAN1aNaRJe	project_manager	Digital programme lead		t	2026-12-18 10:25:53.84237+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
491f53dc-9f79-4149-983c-a29648909333	2026-12-18 10:25:54.069594+05:30	2026-12-18 10:25:54.299744+05:30	Karthik Iyer	karthik@meridian.test	$2a$12$WRhZaPMTREXtG0axOwIhheQl8rpY2KC49ffLe137A5myE9kXNhBdS	team_member	Structural engineer		t	2026-12-18 10:25:54.299743+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
dd37845d-c300-4340-9ee3-3aa909ee4088	2026-12-18 10:25:54.531334+05:30	2026-12-18 10:25:54.771475+05:30	Sneha Patil	sneha@meridian.test	$2a$12$P/GUeoOVTi6WlM/8w1x8muwjiceNlsuUAO6myLRjDCpV04im8gHkG	team_member	Site planner		t	2026-12-18 10:25:54.771474+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
7cec8305-0d0e-4b67-aca6-55e9e40bc05b	2026-12-18 10:25:55.004047+05:30	2026-12-18 10:25:55.238886+05:30	Imran Shaikh	imran@meridian.test	$2a$12$Y6xAcfZ8Zmcip2XMOjJzseLclOxtIHIxvCdo9tH3pjQbIuwJt17Va	team_member	GIS analyst		t	2026-12-18 10:25:55.238886+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
f5171365-566e-49c4-9fff-7972be5d3c47	2026-12-18 10:25:55.471531+05:30	2026-12-18 10:25:55.696285+05:30	Divya Menon	divya@meridian.test	$2a$12$VTs5fGfVJgAneb866N85q.0H94dctyZkoyGhUESa3/XFq1K6xquRy	team_member	Software engineer		t	2026-12-18 10:25:55.696284+05:30	19b0ad14-175b-4772-92c5-b2b6ddfbac6c
36fcdb20-6b37-4b7d-967b-639a6ce6f08f	2026-12-18 10:25:56.056909+05:30	2026-12-18 10:25:56.291697+05:30	Daniel Okafor	daniel@lakeview.test	$2a$12$CFUzmlUuDhJ3McpjQk1eOe0tfpTqHpIvYGbGAaVAJ3jBagTSfu5Xm	org_admin			t	2026-12-18 10:25:56.291697+05:30	04957dc6-da39-44a6-b549-413607b4f13a
a80df25d-42fd-48a4-832a-c2857e179a39	2026-12-18 10:25:56.529672+05:30	2026-12-18 10:25:56.763352+05:30	Maria Santos	maria@lakeview.test	$2a$12$geo.gCipN5hKgt/qc0h.j.KYSUF0F1bQXzOQgntQrvlzrxFHhBPq2	project_manager	Programme manager		t	2026-12-18 10:25:56.763351+05:30	04957dc6-da39-44a6-b549-413607b4f13a
a0011bbe-cbe0-4078-97cf-bbc106e1d893	2026-12-18 10:25:56.997389+05:30	2026-12-18 10:25:57.220798+05:30	Tom Becker	tom@lakeview.test	$2a$12$eVp1YstL87A9EqZDWhOMzuOm7wA2CiDkZB9yFcsP7pBuzqFRJOVqm	team_member	Systems analyst		t	2026-12-18 10:25:57.220797+05:30	04957dc6-da39-44a6-b549-413607b4f13a
75d5ba5b-b595-4d90-88b6-dee25b2e6c37	2026-12-18 10:25:57.44387+05:30	2026-12-18 10:25:57.673402+05:30	Grace Lin	grace@lakeview.test	$2a$12$L9V4Tm/TxGhQ.Duky3wbjevqHbuVZjPMW1PR3Ib8ensatHGgIpTcm	team_member	Clinical trainer		t	2026-12-18 10:25:57.673401+05:30	04957dc6-da39-44a6-b549-413607b4f13a
c34fe763-d1e2-426b-af0e-773d05f90de6	2026-12-18 10:25:57.921823+05:30	2026-12-18 10:25:58.148295+05:30	Hannah Weber	hannah@kestrel.test	$2a$12$/0pSm5OzsEkg/LlgtbdLtOi0knrGaKryxHpWi2PnieHXXN8u7pId.	org_admin			t	2026-12-18 10:25:58.148294+05:30	8830236a-8d8a-4d2f-ae67-d3c00e60ea48
\.


--
-- Name: attachments attachments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (id);


--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);


--
-- Name: comments comments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: platform_settings platform_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_settings
    ADD CONSTRAINT platform_settings_pkey PRIMARY KEY (id);


--
-- Name: project_members project_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (id);


--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);


--
-- Name: projects projects_tenant_id_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_tenant_id_id_key UNIQUE (tenant_id, id);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: support_grants support_grants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_grants
    ADD CONSTRAINT support_grants_pkey PRIMARY KEY (id);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (id);


--
-- Name: tasks tasks_tenant_id_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_tenant_id_id_key UNIQUE (tenant_id, id);


--
-- Name: tenants tenants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tenants
    ADD CONSTRAINT tenants_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: users users_tenant_id_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_tenant_id_id_key UNIQUE (tenant_id, id);


--
-- Name: attachment_tenant_id_task_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX attachment_tenant_id_task_id ON public.attachments USING btree (tenant_id, task_id);


--
-- Name: attachments_storage_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX attachments_storage_key_key ON public.attachments USING btree (storage_key);


--
-- Name: auditlog_tenant_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auditlog_tenant_id_created_at ON public.audit_logs USING btree (tenant_id, created_at);


--
-- Name: auditlog_tenant_id_project_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX auditlog_tenant_id_project_id_created_at ON public.audit_logs USING btree (tenant_id, project_id, created_at);


--
-- Name: comment_tenant_id_task_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX comment_tenant_id_task_id_created_at ON public.comments USING btree (tenant_id, task_id, created_at);


--
-- Name: notification_tenant_id_user_id_read_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notification_tenant_id_user_id_read_at ON public.notifications USING btree (tenant_id, user_id, read_at);


--
-- Name: notification_user_id_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX notification_user_id_created_at ON public.notifications USING btree (user_id, created_at);


--
-- Name: platform_settings_key_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX platform_settings_key_key ON public.platform_settings USING btree (key);


--
-- Name: project_tenant_id_code; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_tenant_id_code ON public.projects USING btree (tenant_id, code);


--
-- Name: project_tenant_id_manager_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_tenant_id_manager_id ON public.projects USING btree (tenant_id, manager_id);


--
-- Name: project_tenant_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX project_tenant_id_status ON public.projects USING btree (tenant_id, status);


--
-- Name: projectmember_project_id_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX projectmember_project_id_user_id ON public.project_members USING btree (project_id, user_id);


--
-- Name: projectmember_tenant_id_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX projectmember_tenant_id_user_id ON public.project_members USING btree (tenant_id, user_id);


--
-- Name: rolepermission_tenant_id_role_permission; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX rolepermission_tenant_id_role_permission ON public.role_permissions USING btree (tenant_id, role, permission);


--
-- Name: session_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX session_expires_at ON public.sessions USING btree (expires_at);


--
-- Name: session_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX session_user_id ON public.sessions USING btree (user_id);


--
-- Name: supportgrant_tenant_id_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX supportgrant_tenant_id_expires_at ON public.support_grants USING btree (tenant_id, expires_at);


--
-- Name: task_tenant_id_assignee_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_assignee_id_status ON public.tasks USING btree (tenant_id, assignee_id, status);


--
-- Name: task_tenant_id_due_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_due_date ON public.tasks USING btree (tenant_id, due_date);


--
-- Name: task_tenant_id_project_id_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX task_tenant_id_project_id_status ON public.tasks USING btree (tenant_id, project_id, status);


--
-- Name: tenant_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenant_created_at ON public.tenants USING btree (created_at);


--
-- Name: tenant_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX tenant_status ON public.tenants USING btree (status);


--
-- Name: tenants_slug_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX tenants_slug_key ON public.tenants USING btree (slug);


--
-- Name: user_tenant_id_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_tenant_id_active ON public.users USING btree (tenant_id, active);


--
-- Name: user_tenant_id_role; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_tenant_id_role ON public.users USING btree (tenant_id, role);


--
-- Name: users_email_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX users_email_key ON public.users USING btree (email);


--
-- Name: attachments attachments_task_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_task_id_same_tenant_fk FOREIGN KEY (tenant_id, task_id) REFERENCES public.tasks(tenant_id, id) ON DELETE CASCADE;


--
-- Name: attachments attachments_tasks_attachments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_tasks_attachments FOREIGN KEY (task_id) REFERENCES public.tasks(id) ON DELETE CASCADE;


--
-- Name: attachments attachments_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: attachments attachments_uploaded_by_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_uploaded_by_same_tenant_fk FOREIGN KEY (tenant_id, uploaded_by) REFERENCES public.users(tenant_id, id);


--
-- Name: attachments attachments_users_uploader; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attachments
    ADD CONSTRAINT attachments_users_uploader FOREIGN KEY (uploaded_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: audit_logs audit_logs_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: comments comments_author_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_author_id_same_tenant_fk FOREIGN KEY (tenant_id, author_id) REFERENCES public.users(tenant_id, id);


--
-- Name: comments comments_task_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_task_id_same_tenant_fk FOREIGN KEY (tenant_id, task_id) REFERENCES public.tasks(tenant_id, id) ON DELETE CASCADE;


--
-- Name: comments comments_tasks_comments; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_tasks_comments FOREIGN KEY (task_id) REFERENCES public.tasks(id) ON DELETE CASCADE;


--
-- Name: comments comments_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: comments comments_users_author; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_users_author FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: notifications notifications_project_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_project_id_same_tenant_fk FOREIGN KEY (tenant_id, project_id) REFERENCES public.projects(tenant_id, id) ON DELETE CASCADE;


--
-- Name: notifications notifications_projects_project; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_projects_project FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_task_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_task_id_same_tenant_fk FOREIGN KEY (tenant_id, task_id) REFERENCES public.tasks(tenant_id, id) ON DELETE CASCADE;


--
-- Name: notifications notifications_tasks_task; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_tasks_task FOREIGN KEY (task_id) REFERENCES public.tasks(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_user_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_id_same_tenant_fk FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE;


--
-- Name: notifications notifications_users_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_users_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_project_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_project_id_same_tenant_fk FOREIGN KEY (tenant_id, project_id) REFERENCES public.projects(tenant_id, id) ON DELETE CASCADE;


--
-- Name: project_members project_members_projects_members; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_projects_members FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_user_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_user_id_same_tenant_fk FOREIGN KEY (tenant_id, user_id) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE;


--
-- Name: project_members project_members_users_user; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_users_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: projects projects_created_by_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_created_by_same_tenant_fk FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id);


--
-- Name: projects projects_manager_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_manager_id_same_tenant_fk FOREIGN KEY (tenant_id, manager_id) REFERENCES public.users(tenant_id, id);


--
-- Name: projects projects_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: projects projects_users_creator; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_users_creator FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: projects projects_users_manager; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_users_manager FOREIGN KEY (manager_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: role_permissions role_permissions_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: sessions sessions_users_sessions; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_users_sessions FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: support_grants support_grants_granted_by_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_grants
    ADD CONSTRAINT support_grants_granted_by_same_tenant_fk FOREIGN KEY (tenant_id, granted_by) REFERENCES public.users(tenant_id, id) ON DELETE CASCADE;


--
-- Name: support_grants support_grants_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_grants
    ADD CONSTRAINT support_grants_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: support_grants support_grants_users_granter; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_grants
    ADD CONSTRAINT support_grants_users_granter FOREIGN KEY (granted_by) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: tasks tasks_assignee_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_assignee_id_same_tenant_fk FOREIGN KEY (tenant_id, assignee_id) REFERENCES public.users(tenant_id, id);


--
-- Name: tasks tasks_created_by_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_created_by_same_tenant_fk FOREIGN KEY (tenant_id, created_by) REFERENCES public.users(tenant_id, id);


--
-- Name: tasks tasks_project_id_same_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_project_id_same_tenant_fk FOREIGN KEY (tenant_id, project_id) REFERENCES public.projects(tenant_id, id) ON DELETE CASCADE;


--
-- Name: tasks tasks_projects_tasks; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_projects_tasks FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE CASCADE;


--
-- Name: tasks tasks_tenant_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_tenant_fk FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- Name: tasks tasks_users_assignee; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_users_assignee FOREIGN KEY (assignee_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: tasks tasks_users_creator; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_users_creator FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: users users_tenants_users; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_tenants_users FOREIGN KEY (tenant_id) REFERENCES public.tenants(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--


