# RFC 95: Distribution of NWG/RFC's through the NIC

Steve Crocker, at UCLA, circulated this one-page notice on 4 February 1971. The Network Information Center at SRI was establishing a Station Agent and a Technical Liaison Contact at every site, and in Crocker's opinion the Network Working Group's own mailing list now largely duplicated that distribution system. Rather than maintain both, he replaced the list with four rules: fall back to each site's current note receiver where no liaison had been appointed, mail only to liaisons and to people not at a site, keep RFC and NIC number assignment with Jeanne North at SRI on a per-site-group Enterprise or Zenith number, and let authors distribute their own notes provided they told Mrs. North, mailing airmail or first class depending upon distance.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc95.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc95.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; obsoleted_by: RFC155; updates: none; updated_by: none; obsoletes: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Mailing-list deduplication against an authoritative directory; on-call rota resolution with a team-lead fallback; distribution-group audits that report who silently loses a notification after a policy change. Selected: a distribution-list resolver that applies RFC 95's four rules to a site table and reports the resulting recipient list, the people dropped from the old list, per-dialling-group site counts and the airmail/first-class split. RFC 95 inspires an administrative tool rather than a wire protocol: it changes who receives paper, not how bits are framed.

## Boundaries and tradeoffs

The distance threshold is an input because the RFC says only "depending upon distance" and names no boundary; at exactly the threshold a mailing falls to airmail. Distances in miles are likewise constructed inputs, measured notionally from the NIC at Menlo Park, since the note records no distances. The 1971 Enterprise and Zenith numbers are transcribed for study and are never dialled.

Three cases in `sites.json` are constructions, not transcriptions, and are labelled here because they carry the exercise's findings:

- **RADC has neither an appointed liaison nor a recorded note receiver.** The note prints Thomas Lawrence as RADC's Technical Liaison Contact. Here he appears instead as an old-mailing-list member at RADC with nothing recorded against the site, so the missing-contact gap and a drop at a contact-less site are both exercised.
- **SUHP has no appointed liaison.** Edward A. Feigenbaum, whom the note prints for SUHP, is modelled as its current note receiver, so rule 1's fallback is exercised and he is inherited rather than appointed.
- **John T. Melvin covers both SRI-ARC and SRAI.** The note prints him for SRI-ARC and Michael Wilbur for SRAI; making one person serve both sites is how the duplicate-liaison flag is exercised, and Michael Wilbur then appears as an old-mailing-list member at SRAI.

Everything else is transcribed from the note: the site abbreviations, the five dialling groups and their membership, the three named people on the current mailing list who are not at a site (Alfred Cocanower of MERIT, Douglas McKay of IBM, Thomas O'Sullivan of Raytheon), and the Technical Liaison Contacts. Where the note lists two contacts for one site, the second is modelled as an old-mailing-list member at that site, which is why Dan Murphy (BBN), William Kantrowitz (LINC) and Steve Crocker (UCLA) appear as dropped. The note's dialling table spells two sites "BB&N" and "MITR" while its contact list spells them "BBN" and "MITRE"; the fixture normalises to the contact list's spelling. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/distribution95 < cmd/distribution95/sites.json
go run ./cmd/distribution95 -html < cmd/distribution95/sites.json > docs/rfc95/index.html
go test -race ./cmd/distribution95
go vet ./cmd/distribution95
go build ./cmd/distribution95
```

Actual executed Go output:

```json
{
  "airmail_threshold_miles": 1000,
  "sites": [
    {
      "name": "SRI-ARC",
      "contact": "John T. Melvin",
      "contact_source": "appointed",
      "in_dialling_group": false,
      "distance_miles": 0,
      "mail_class": "first class"
    },
    {
      "name": "ARPA",
      "contact": "Dr. Lawrence G. Roberts",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 1-0740",
      "in_dialling_group": true,
      "distance_miles": 2440,
      "mail_class": "airmail"
    },
    {
      "name": "BBN",
      "contact": "Robert Kahn",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2700,
      "mail_class": "airmail"
    },
    {
      "name": "CASE",
      "contact": "John Barden",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2200,
      "mail_class": "airmail"
    },
    {
      "name": "CMU",
      "contact": "Harold R. Van Zoeren",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 9074",
      "in_dialling_group": true,
      "distance_miles": 2370,
      "mail_class": "airmail"
    },
    {
      "name": "CCA",
      "contact": "Richard Winter",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2700,
      "mail_class": "airmail"
    },
    {
      "name": "HARV",
      "contact": "Robert Sundberg",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2700,
      "mail_class": "airmail"
    },
    {
      "name": "ILL",
      "contact": "James Madden",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 1074",
      "in_dialling_group": true,
      "distance_miles": 1830,
      "mail_class": "airmail"
    },
    {
      "name": "LINC",
      "contact": "Joel Winett",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2700,
      "mail_class": "airmail"
    },
    {
      "name": "MAC",
      "contact": "Albert Vezza",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 0740",
      "in_dialling_group": true,
      "distance_miles": 2700,
      "mail_class": "airmail"
    },
    {
      "name": "MITRE",
      "contact": "David Wood",
      "contact_source": "appointed",
      "dialling_group": "Enterprise 1-0740",
      "in_dialling_group": true,
      "distance_miles": 2440,
      "mail_class": "airmail"
    },
    {
      "name": "RADC",
      "contact_source": "missing",
      "in_dialling_group": false,
      "distance_miles": 2560,
      "mail_class": "none"
    },
    {
      "name": "RAND",
      "contact": "John Heafner",
      "contact_source": "appointed",
      "dialling_group": "Zenith 9-0740",
      "in_dialling_group": true,
      "distance_miles": 350,
      "mail_class": "first class"
    },
    {
      "name": "SDC",
      "contact": "Abe Landsberg",
      "contact_source": "appointed",
      "dialling_group": "Zenith 9-0740",
      "in_dialling_group": true,
      "distance_miles": 350,
      "mail_class": "first class"
    },
    {
      "name": "SRAI",
      "contact": "John T. Melvin",
      "contact_source": "appointed",
      "in_dialling_group": false,
      "distance_miles": 0,
      "mail_class": "first class"
    },
    {
      "name": "SUAI",
      "contact": "James A. (Andy) Moorer",
      "contact_source": "appointed",
      "in_dialling_group": false,
      "distance_miles": 10,
      "mail_class": "first class"
    },
    {
      "name": "SUHP",
      "contact": "Edward A. Feigenbaum",
      "contact_source": "inherited",
      "in_dialling_group": false,
      "distance_miles": 10,
      "mail_class": "first class"
    },
    {
      "name": "UCLA",
      "contact": "Ari Ollikainen",
      "contact_source": "appointed",
      "dialling_group": "Zenith 9-0740",
      "in_dialling_group": true,
      "distance_miles": 350,
      "mail_class": "first class"
    },
    {
      "name": "UCSB",
      "contact": "James White",
      "contact_source": "appointed",
      "dialling_group": "Zenith 9-0740",
      "in_dialling_group": true,
      "distance_miles": 280,
      "mail_class": "first class"
    },
    {
      "name": "UTAH",
      "contact": "Barry D. Wessler",
      "contact_source": "appointed",
      "dialling_group": "Zenith 9-0740",
      "in_dialling_group": true,
      "distance_miles": 730,
      "mail_class": "first class"
    }
  ],
  "recipients": [
    {
      "name": "John T. Melvin",
      "reason": "technical liaison contact",
      "sites": [
        "SRI-ARC",
        "SRAI"
      ]
    },
    {
      "name": "Dr. Lawrence G. Roberts",
      "reason": "technical liaison contact",
      "sites": [
        "ARPA"
      ]
    },
    {
      "name": "Robert Kahn",
      "reason": "technical liaison contact",
      "sites": [
        "BBN"
      ]
    },
    {
      "name": "John Barden",
      "reason": "technical liaison contact",
      "sites": [
        "CASE"
      ]
    },
    {
      "name": "Harold R. Van Zoeren",
      "reason": "technical liaison contact",
      "sites": [
        "CMU"
      ]
    },
    {
      "name": "Richard Winter",
      "reason": "technical liaison contact",
      "sites": [
        "CCA"
      ]
    },
    {
      "name": "Robert Sundberg",
      "reason": "technical liaison contact",
      "sites": [
        "HARV"
      ]
    },
    {
      "name": "James Madden",
      "reason": "technical liaison contact",
      "sites": [
        "ILL"
      ]
    },
    {
      "name": "Joel Winett",
      "reason": "technical liaison contact",
      "sites": [
        "LINC"
      ]
    },
    {
      "name": "Albert Vezza",
      "reason": "technical liaison contact",
      "sites": [
        "MAC"
      ]
    },
    {
      "name": "David Wood",
      "reason": "technical liaison contact",
      "sites": [
        "MITRE"
      ]
    },
    {
      "name": "John Heafner",
      "reason": "technical liaison contact",
      "sites": [
        "RAND"
      ]
    },
    {
      "name": "Abe Landsberg",
      "reason": "technical liaison contact",
      "sites": [
        "SDC"
      ]
    },
    {
      "name": "James A. (Andy) Moorer",
      "reason": "technical liaison contact",
      "sites": [
        "SUAI"
      ]
    },
    {
      "name": "Edward A. Feigenbaum",
      "reason": "technical liaison contact",
      "sites": [
        "SUHP"
      ]
    },
    {
      "name": "Ari Ollikainen",
      "reason": "technical liaison contact",
      "sites": [
        "UCLA"
      ]
    },
    {
      "name": "James White",
      "reason": "technical liaison contact",
      "sites": [
        "UCSB"
      ]
    },
    {
      "name": "Barry D. Wessler",
      "reason": "technical liaison contact",
      "sites": [
        "UTAH"
      ]
    },
    {
      "name": "Alfred Cocanower",
      "reason": "not at a site"
    },
    {
      "name": "Douglas McKay",
      "reason": "not at a site"
    },
    {
      "name": "Thomas O'Sullivan",
      "reason": "not at a site"
    }
  ],
  "dropped": [
    {
      "name": "Dan Murphy",
      "site": "BBN",
      "site_contact": "Robert Kahn"
    },
    {
      "name": "William Kantrowitz",
      "site": "LINC",
      "site_contact": "Joel Winett"
    },
    {
      "name": "Michael Wilbur",
      "site": "SRAI",
      "site_contact": "John T. Melvin"
    },
    {
      "name": "Steve Crocker",
      "site": "UCLA",
      "site_contact": "Ari Ollikainen"
    },
    {
      "name": "Thomas Lawrence",
      "site": "RADC"
    }
  ],
  "sites_without_any_contact": [
    "RADC"
  ],
  "liaison_for_multiple_sites": [
    {
      "name": "John T. Melvin",
      "reason": "technical liaison contact",
      "sites": [
        "SRI-ARC",
        "SRAI"
      ]
    }
  ],
  "sites_in_no_dialling_group": [
    "SRI-ARC",
    "RADC",
    "SRAI",
    "SUAI",
    "SUHP"
  ],
  "dialling_group_site_counts": [
    {
      "number": "Enterprise 0740",
      "sites": 6
    },
    {
      "number": "Enterprise 1-0740",
      "sites": 2
    },
    {
      "number": "Enterprise 9074",
      "sites": 1
    },
    {
      "number": "Enterprise 1074",
      "sites": 1
    },
    {
      "number": "Zenith 9-0740",
      "sites": 5
    }
  ],
  "airmail_mailings": 10,
  "first_class_mailings": 9
}
```

Input is one JSON object: 1..100 sites with a name, an optional appointed liaison, an optional current note receiver and a non-negative distance; a mailing list of named people each marked as at a site or not; dialling groups, each with a non-blank number and at least one known site, no site in two groups; and a non-negative airmail threshold. At most 300 people in total, counting mailing-list entries plus every recorded liaison and receiver. Unknown fields, trailing JSON, a blank name, an entry at an unknown site, an empty group, a duplicate site and a negative distance all exit nonzero. A site with no contact at all, a dropped recipient, a person covering two sites and a site in no dialling group are findings, not errors: the report names them and still produces a list.

Tests are in model_test.go and are table-driven: rule 1's three outcomes, rule 2's recipient and dropped lists, the duplicate-liaison flag, ungrouped sites, rule 4's threshold boundary at 999/1000/1001 miles, the largest configured input, HTML escaping, and every rejection above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc95/) is static saved Go output, not a live backend.
