-- CI only, as the non-superuser administrator after provisioning.
\set ON_ERROR_STOP on
DO $$
BEGIN
 IF current_user <> 'naukri247admin' OR (SELECT rolsuper FROM pg_roles WHERE rolname=current_user)
 THEN RAISE EXCEPTION 'wrong provisioning identity'; END IF;
 IF (SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname='jobs') <> 'naukri247_crawler'
    OR has_schema_privilege(current_user, 'jobs', 'USAGE,CREATE')
 THEN RAISE EXCEPTION 'fixture admin must not own or use jobs'; END IF;
 IF pg_has_role(current_user, 'naukri247_api', 'SET')
    OR pg_has_role(current_user, 'naukri247_api', 'USAGE')
 THEN RAISE EXCEPTION 'temporary app access retained'; END IF;
 IF EXISTS (SELECT 1 FROM pg_auth_members m JOIN pg_roles r ON r.oid=m.roleid
            WHERE r.rolname='naukri247_api' AND m.member=(SELECT oid FROM pg_roles WHERE rolname=current_user)
            AND (m.set_option OR m.inherit_option OR NOT m.admin_option))
 THEN RAISE EXCEPTION 'unexpected API membership'; END IF;
END $$;
