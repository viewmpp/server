\set ON_ERROR_STOP on
\pset null 'NULL'
\if :{?paddle}
\else
    \set paddle '{}'
\endif

WITH period AS (
    SELECT :'start_day'::date AS start_day, :'until_day'::date AS until_day
), activity AS (
    SELECT
        count(DISTINCT day) AS days_with_events,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors'), 0) AS visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:upload_ok'), 0) AS working_uploads,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_xlsx:converter'), 0) AS converter_excel_sent,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_card'), 0) AS cards_after_excel,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_sample_open'), 0) AS sample_page_clicks,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_sample_click'), 0) AS sample_card_clicks,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_sample'), 0) AS sample_reports_sent,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_sample:after_excel'), 0) AS samples_from_card,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors_report_sample'), 0) AS sample_visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_line'), 0) AS line_shows,
        COALESCE(sum(total) FILTER (WHERE name = 'external:report_line:after_export'), 0) AS line_shows_after_export,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors_report_line'), 0) AS line_visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report'), 0) AS offer_shows,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors_report_offer'), 0) AS offer_visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report:viewer'), 0) AS shows_from_viewer,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report:after_excel'), 0) AS shows_from_card,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report:line'), 0) AS shows_from_line,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report:after_export'), 0) AS shows_after_export,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_shown:report:after_sample'), 0) AS shows_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report'), 0) AS offer_clicks,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors_report_click'), 0) AS click_visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report:viewer'), 0) AS clicks_from_viewer,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report:after_excel'), 0) AS clicks_from_card,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report:line'), 0) AS clicks_from_line,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report:after_export'), 0) AS clicks_after_export,
        COALESCE(sum(total) FILTER (WHERE name = 'external:paywall_click:report:after_sample'), 0) AS clicks_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'external:checkout_start:pass'), 0) AS pass_checkouts,
        COALESCE(sum(total) FILTER (WHERE name = 'external:checkout_start:monthly'), 0) AS monthly_checkouts,
        COALESCE(sum(total) FILTER (WHERE name = 'external:checkout_start:yearly'), 0) AS yearly_checkouts,
        COALESCE(sum(total) FILTER (WHERE name = 'external:checkout_start:after_sample'), 0) AS checkouts_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'live:pass_purchased'), 0) AS pass_grants,
        COALESCE(sum(total) FILTER (WHERE name = 'live:pass_buyers'), 0) AS pass_buyer_account_days,
        COALESCE(sum(total) FILTER (WHERE name = 'live:pass_buyers:after_sample'), 0) AS pass_buyer_days_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'live:pass_report_recipients'), 0) AS pass_recipient_account_days,
        COALESCE(sum(total) FILTER (WHERE name = 'live:pass_report_recipients:after_sample'), 0) AS pass_recipient_days_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report'), 0) AS working_reports_sent,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:resume'), 0) AS reports_after_access_check,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:pass'), 0) AS pass_reports,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:monthly'), 0) AS monthly_reports,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:yearly'), 0) AS yearly_reports,
        COALESCE(sum(total) FILTER (WHERE name = 'visitors_report_live'), 0) AS live_report_visitor_days,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:live_after_sample'), 0) AS live_reports_after_sample,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:live_resume'), 0) AS live_reports_after_access_check,
        COALESCE(sum(total) FILTER (WHERE name = 'external:export_report:lookup_failed'), 0) AS plan_lookup_errors
    FROM event_counts
    CROSS JOIN period
    WHERE day >= start_day AND day < until_day
), payments AS (
    SELECT p.*, first_pass + first_monthly + first_yearly AS first_buyers
    FROM jsonb_to_record(:'paddle'::jsonb) AS p(
        reconciled_on date, first_pass integer, first_monthly integer, first_yearly integer,
        net_usd numeric, refunds_usd numeric, confirmed_recipients integer
    )
), reconciled AS (
    SELECT payments.*
    FROM payments CROSS JOIN period
    WHERE reconciled_on >= until_day - 1 AND isfinite(reconciled_on)
      AND first_pass >= 0 AND first_monthly >= 0 AND first_yearly >= 0
      AND net_usd > '-Infinity'::numeric AND net_usd < 'Infinity'::numeric
      AND refunds_usd >= 0 AND refunds_usd < 'Infinity'::numeric
      AND (first_buyers > 0 OR (net_usd = 0 AND refunds_usd = 0))
      AND (confirmed_recipients IS NULL OR confirmed_recipients BETWEEN 0 AND first_buyers)
)
SELECT
    start_day, until_day AS until_day_exclusive, until_day - start_day AS calendar_days,
    CASE
        WHEN :'paddle'::jsonb = '{}'::jsonb THEN 'not_reconciled'
        WHEN reconciled_on IS NULL THEN 'invalid_reconciliation'
        ELSE 'reconciled'
    END AS payment_status,
    round(100 * net_usd / NULLIF(working_uploads, 0), 2) AS net_first_usd_per_100_uploads,
    reconciled.*,
    pass_checkouts + monthly_checkouts + yearly_checkouts AS all_live_checkouts,
    pass_reports + monthly_reports + yearly_reports AS live_plan_reports,
    activity.*
FROM period
CROSS JOIN activity
LEFT JOIN reconciled ON true
WHERE isfinite(start_day) AND isfinite(until_day) AND start_day < until_day
\gx
