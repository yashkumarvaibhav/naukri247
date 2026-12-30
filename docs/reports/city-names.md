# City names · 2026-12-30

## Progress

Task branch `task/city-names` from `b41b77d8`. Rules version 8.

The 127 named texts cover 245 jobs. The 63 unresolved texts cover 89. These are review counts, not a measured backfill. The display pass runs after CR-5 and cannot supply evidence to the overseas gate. Short names require state context. The website renders and searches feed locations directly. Only its test changed. The seed test pairs `e6data` with the assumed domain `e6data.com`. No board was added.

Chennai, Noida and Sanand already parse from the flat labels. Reusing a stored description could replace list cities with an empty slice. Unchanged enterprise listings could skip writing cities entirely. Preserve populated detail cities, fill empty ones and update search IDs on presence-only rows. A joined label cannot prove the original field boundaries or why a specific live job lost its city. Foreign structured countries still win.

## Actions evidence

* `6f0ffd9ad44e74b6fa87c4fc817adb3e55c96cf1`, [crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52662761382/job/162974930778). TestCityNames returned no Ahmedabad or Thrissur and only Pune for Pune plus Gwalior. TestDisplayCityDoesNotChangeScope returned remote India with no city. The fix superseded the crawl job before it finished.
* `aeb5a47075580ec1381f11e27760d96a52a24abe`, [crawler / other](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52663127420/job/162976273686). TestJudgeCityAliases found 216 API entries versus 217 crawler aliases. Added the missing pre-existing spelling `bengalore`.

Push to the task branch for the crawler, API and web workflows. Verification uses `gh run list --branch task/city-names`, `gh run view <id> --json jobs` and job logs. No local tests, live replay, release or database access. Final run IDs are in the handoff.

## Decisions in input order

Kind 1 includes existing spellings, 2 means a locality, 3 an independent place and 4 insufficient evidence. The table describes the supplied wording. Actual fields and the original admission decision still govern. IN at the end represents a country field. Row 150 omits contact details.

| # | Text | Kind | City | Reason |
|---|---|---|---|---|
| 1 | Shaikpet Telangana India Shaikpet Telangana India | 2 | Hyderabad | Shaikpet |
| 2 | Banglorenorth India Banglorenorth India | 1 | Bengaluru | North spelling |
| 3 | Sanand - 303A - AT/SSD/MOD, India | 1 | Sanand | Known town |
| 4 | Ahmadabad City Gujarat India Ahmadabad City Gujarat India | 1 | Ahmedabad | Alternate spelling |
| 5 | Finvasia Center - SF SAS Nagar PB IN | 1 | Mohali | Punjab SAS Nagar |
| 6 | Ahmadabad City India Ahmadabad City India | 1 | Ahmedabad | Alternate spelling |
| 7 | Saidapet Tamil Nadu India Saidapet Tamil Nadu India | 2 | Chennai | Saidapet |
| 8 | Valsad Valsad GJ IN | 3 | Valsad | Gujarat town |
| 9 | Mitratech India | 4 | none | Employer only |
| 10 | Mundra, Gujarat, India IN | 3 | Mundra | Gujarat port |
| 11 | Gwalior Madhya Pradesh India Gwalior Madhya Pradesh India | 3 | Gwalior | MP city |
| 12 | Andheri Andheri Maharashtra IN | 2 | Mumbai | Andheri |
| 13 | India Office #1 145 5ht main road, Sector 6th,. HSR India | 4 | none | Street and initials |
| 14 | Kondapur Telangana IN | 2 | Hyderabad | Kondapur |
| 15 | Netrang SHT Bharuch GJ IN | 4 | none | Town versus district unclear |
| 16 | Hyderbad, India | 1 | Hyderabad | Misspelling |
| 17 | Rangareddy Telangana India Rangareddy Telangana India | 4 | none | District |
| 18 | Haveli India Haveli India | 4 | none | Taluka |
| 19 | Goregaon West Maharashtra India Goregaon West Maharashtra India | 2 | Mumbai | Western suburb |
| 20 | Malad West India Malad West India | 2 | Mumbai | Western suburb |
| 21 | Thrissur, Kerala, India IN | 3 | Thrissur | Kerala city |
| 22 | Sadar Bazar Haryana India Sadar Bazar Haryana India | 4 | none | Shared market name |
| 23 | Sahibzada Ajit Singh Nagar Sahibzada Ajit Singh Nagar Punjab IN | 1 | Mohali | Full name |
| 24 | Goregaon Maharashtra IN | 4 | none | Also separate Maharashtra towns |
| 25 | Alappuzha, Kerala (On-site) | 3 | Alappuzha | Kerala city |
| 26 | Alappuzha, Kerala | 3 | Alappuzha | Kerala city |
| 27 | Somajiguda Telangana India Somajiguda Telangana India | 2 | Hyderabad | Somajiguda |
| 28 | Malad West Maharashtra India Malad West Maharashtra India | 2 | Mumbai | Western suburb |
| 29 | Zirakpur Punjab India Zirakpur Punjab India | 3 | Zirakpur | Punjab town |
| 30 | Andheri, Maharashtra Full Time | 2 | Mumbai | Andheri |
| 31 | Portugal PT \| India IN | 4 | none | Countries only |
| 32 | Maneja, Gujarat, India | 2 | Vadodara | Maneja locality |
| 33 | Kondapur, Telangāna, 500084 Kondapur Telangāna India | 2 | Hyderabad | Kondapur postal area |
| 34 | Head Office Benguluru KA IN | 1 | Bengaluru | Misspelling |
| 35 | Benguluru India Benguluru Karnataka India | 1 | Bengaluru | Misspelling |
| 36 | Sirkazhi Tamil Nadu India Sirkazhi Tamil Nadu India | 3 | Sirkazhi | Tamil Nadu town |
| 37 | Perinthalmanna Perinthalmanna KL IN | 3 | Perinthalmanna | Kerala town |
| 38 | Bhubaneshwar Odisha India Bhubaneshwar Odisha India | 1 | Bhubaneswar | Alternate spelling |
| 39 | Location: Alappuzha, Kerala (On-site) | 3 | Alappuzha | Kerala city |
| 40 | Infopark Thrissur | 4 | none | No explicit India field in text |
| 41 | Chikhli | 4 | none | Multiple states |
| 42 | Registered Office Ameenpur TG IN | 3 | Ameenpur | Telangana municipality |
| 43 | Ujjain Madhya Pradesh India Ujjain Madhya Pradesh India | 3 | Ujjain | MP city |
| 44 | Pardi Gujarat India Pardi Gujarat India | 3 | Pardi | Gujarat town |
| 45 | Pollachi Tamil Nadu India Pollachi Tamil Nadu India | 3 | Pollachi | Tamil Nadu town |
| 46 | Perambur Purasawalkam India Perambur Purasawalkam India | 2 | Chennai | Two localities |
| 47 | India (Noida) Austin Texas USA | 1 | Noida | Known Indian office |
| 48 | Maheshwaram Telangana, India. TG IN | 3 | Maheshwaram | Telangana town |
| 49 | Seri Lingampally Telangana India Seri Lingampally Telangana India | 2 | Hyderabad | Spaced locality |
| 50 | Serilingampally Telangana India Serilingampally Telangana India | 2 | Hyderabad | Locality |
| 51 | Royapettah, Tamil Nadu, India | 2 | Chennai | Royapettah |
| 52 | Chennai, TN | 1 | Chennai | Known city |
| 53 | Ernakulam, Kerala, India IN | 4 | none | District or urban area |
| 54 | Jammu Jammu and Kashmir India Jammu Jammu and Kashmir India | 3 | Jammu | Separate city before territory |
| 55 | Raigarh, Chhattisgarh, India IN | 3 | Raigarh | Chhattisgarh city |
| 56 | Bhuj, Gujarat, India IN | 3 | Bhuj | Gujarat city |
| 57 | Shirwal, Maharashtra, India IN | 3 | Shirwal | Maharashtra town |
| 58 | Vapi Gujarat IN | 3 | Vapi | Gujarat city |
| 59 | India Offsite (ZIN99), More... | 4 | none | Offsite code |
| 60 | Chhatrapati Sambhajinagar Maharashtra IN | 1 | Aurangabad | Renamed city |
| 61 | Kondapur, Telangana, India | 2 | Hyderabad | Kondapur |
| 62 | Thrissur Kerala India Thrissur Kerala India | 3 | Thrissur | Kerala city |
| 63 | Sulthan Bathery Kerala India Sulthan Bathery Kerala India | 3 | Sulthan Bathery | Kerala town |
| 64 | Jodhpur, India Jodhpur RJ IN | 3 | Jodhpur | Rajasthan city |
| 65 | India India \| Niural Nepal Lalitpur Bagmati Nepal | 4 | none | Only Nepal names a town |
| 66 | Sirkazhi Tamilnadu India Sirkazhi Tamilnadu India | 1 | Sirkazhi | Joined state spelling |
| 67 | Colombia; India; Mexico; Poland; Romania; United States of America | 4 | none | Countries only |
| 68 | United States, Portugal, India | 4 | none | Countries only |
| 69 | India; Jakarta, Indonesia; Kuala Lumpur, Malaysia; Singapore, Singapore | 4 | none | Indian city absent |
| 70 | Andheri Maharashtra IN \| Jogeshwari Maharashtra IN \| Dadar Maharashtra IN \| Meera Road Maharashtra IN \| Matunga Maharashtra IN | 2 | Mumbai | Several Mumbai suburbs |
| 71 | Latin America Latin America IN | 4 | none | Contradictory geography |
| 72 | 1401-G-India: RIICO Heavy Industrial Area, Jodhpur | 3 | Jodhpur | Named industrial address |
| 73 | Sanand - 303C - Facilities/Construction, India | 1 | Sanand | Known town |
| 74 | Koraput Odisha India Koraput Odisha India | 3 | Koraput | Odisha town |
| 75 | Andheri Maharashtra IN | 2 | Mumbai | Andheri |
| 76 | Pimpalner Cluster Sakri MH IN | 4 | none | Cluster and taluka |
| 77 | Samastipur Samastipur BR IN | 3 | Samastipur | Repeated town |
| 78 | Khavda Khavda GJ IN | 3 | Khavda | Gujarat settlement |
| 79 | Jhagadia Gujarat IN | 3 | Jhagadia | Gujarat town |
| 80 | Savli, Gujarat, India | 3 | Savli | Gujarat town |
| 81 | Gadu Gadu GJ IN | 4 | none | Short name unclear |
| 82 | Bangkok, Thailand; India; Kuala Lumpur, Malaysia; Manila, Philippines; Singapore, Singapore | 4 | none | Indian city absent |
| 83 | Jalalabad Uttar Pradesh India Jalalabad Uttar Pradesh India | 4 | none | Multiple UP towns |
| 84 | Kalyan India Kalyan India | 4 | none | Common name without state |
| 85 | Vasai-Virar India Vasai-Virar India | 3 | Vasai-Virar | Municipal city |
| 86 | Pimpri-Chinchwad India Pimpri-Chinchwad India | 3 | Pimpri-Chinchwad | Municipal city |
| 87 | Panvel India Panvel India | 3 | Panvel | Separate city |
| 88 | Baramati India Baramati India | 3 | Baramati | Separate town |
| 89 | Talegaon Dabhade India Talegaon Dabhade India | 3 | Talegaon Dabhade | Separate town |
| 90 | Jammu Jammu IN | 3 | Jammu | Repeated city |
| 91 | Jalgaon, Maharashtra, India IN | 3 | Jalgaon | Maharashtra city |
| 92 | Sinnar, Maharashtra, India IN | 3 | Sinnar | Maharashtra town |
| 93 | Rohad, Haryana, India IN | 3 | Rohad | Haryana settlement |
| 94 | Kannur kannur KL IN | 3 | Kannur | Kerala city |
| 95 | Pantnagar, Uttarakhand, India Pantnagar Uttarakhand India | 3 | Pantnagar | Uttarakhand town |
| 96 | Fatorda, Margao- India \| Onsite / Remote | 3 | Margao | Named beside Fatorda |
| 97 | Hybrid Automation Architecture | 4 | none | Technical phrase |
| 98 | Hybrid identity environments | 4 | none | Technical phrase |
| 99 | Infopark, Thrissur | 4 | none | No explicit India field in text |
| 100 | Ernakulam, Kerala | 4 | none | District or urban area |
| 101 | Koratty, Kerala | 3 | Koratty | Kerala town |
| 102 | Remote/Hybrid (Optional) | 4 | none | Work mode only |
| 103 | Kollam, Kerala | 3 | Kollam | Kerala city |
| 104 | Kerala: Corporate Office | 4 | none | State only |
| 105 | Pilkhuwa, Hapur | 4 | none | No India field and two place levels |
| 106 | Preferred Location: Kerala | 4 | none | State only |
| 107 | Jalandhar, Punjab, India IN | 3 | Jalandhar | Punjab city |
| 108 | Hosapete, Karnataka, India IN | 3 | Hosapete | Karnataka city |
| 109 | Karimnagar, Telangana, India IN | 3 | Karimnagar | Telangana city |
| 110 | India IN \| United Kingdom GB | 4 | none | Countries only |
| 111 | United States US \| India IN | 4 | none | Countries only |
| 112 | Taramani India Taramani India | 2 | Chennai | Taramani |
| 113 | Kadi India Kadi India | 4 | none | Short name without state |
| 114 | India Office SAS Nagar PB IN | 1 | Mohali | Punjab SAS Nagar |
| 115 | Bangaluru Karnataka India Bangaluru Karnataka India | 1 | Bengaluru | Misspelling |
| 116 | Erandwane India Erandwane India | 2 | Pune | Erandwane |
| 117 | Ahnedabad IN Ahnedabad IN | 1 | Ahmedabad | Misspelling |
| 118 | Devanahalli Karnataka India Devanahalli Karnataka India | 3 | Devanahalli | Karnataka town |
| 119 | Nampally Telangana India Nampally Telangana India | 4 | none | Multiple Telangana places |
| 120 | Trivendrum Kerala India Trivendrum Kerala India | 1 | Thiruvananthapuram | Trivandrum variant |
| 121 | Joka West Bengal India Joka West Bengal India | 2 | Kolkata | Joka locality |
| 122 | Ernakulam India Ernakulam India | 4 | none | District or urban area |
| 123 | Sector-17 India Sector-17 India | 4 | none | Shared sector number |
| 124 | Haveli Maharashtra India Haveli Maharashtra India | 4 | none | Taluka |
| 125 | Madhapur Telangana India Madhapur Telangana India | 2 | Hyderabad | Telangana locality |
| 126 | Hydrabad India Hydrabad India | 1 | Hyderabad | Misspelling |
| 127 | Sector-17 Haryana India Sector-17 Haryana India | 4 | none | Shared sector number |
| 128 | FLORHAM PARK | 4 | none | Foreign place |
| 129 | United Kingdom na KA IN | 4 | none | Conflicting geography |
| 130 | Canada California KA IN \| New York New York NY US \| North Carolina North Carolina NC US | 4 | none | Foreign addresses |
| 131 | New Town West Bengal India New Town West Bengal India | 3 | New Town | West Bengal township |
| 132 | Anantapur Anantapur Andhra Pradesh IN | 3 | Anantapur | Andhra Pradesh city |
| 133 | Ambernath, India IN | 3 | Ambernath | Separate town |
| 134 | USA India USA India | 4 | none | Countries only |
| 135 | Lahore India Lahore India | 4 | none | Conflicting geography |
| 136 | Kharghar India Kharghar India | 2 | Navi Mumbai | Kharghar node |
| 137 | Beleghata West Bengal India Beleghata West Bengal India | 2 | Kolkata | Beleghata |
| 138 | Madhapur India Madhapur India | 4 | none | Shared locality without state |
| 139 | Amalapuram, Andhra Pradesh, India IN | 3 | Amalapuram | Andhra Pradesh town |
| 140 | Nandyal, Andhra Pradesh, India IN | 3 | Nandyal | Andhra Pradesh city |
| 141 | Pan India - Across Metro Cities | 4 | none | National scope |
| 142 | IBOTIX Pvt Ltd. | 4 | none | Employer only |
| 143 | Pan India/ World | 4 | none | National scope |
| 144 | Kandivali Plant (AD), Kandivali Plant (AD), IN IN | 2 | Mumbai | Kandivali |
| 145 | Dhubri Part, Assam, India IN | 3 | Dhubri | Town subdivision |
| 146 | Search | 4 | none | Search control |
| 147 | Nendrasys - India | 4 | none | Employer only |
| 148 | Search Search | 4 | none | Search control |
| 149 | Global / Hybrid | 4 | none | Work mode only |
| 150 | [phone and sales email] | 4 | none | Contact details |
| 151 | Virtual | 4 | none | Work mode only |
| 152 | Laksar India Laksar India | 3 | Laksar | Separate town |
| 153 | Jammu Jammu & Kashmir India Jammu Jammu & Kashmir India | 3 | Jammu | Separate city before territory |
| 154 | INDIA - PHALTAN - TCL, IN IN | 3 | Phaltan | Named town |
| 155 | Greece GR \| India IN \| Malaysia MY | 4 | none | Countries only |
| 156 | Poland PL \| India IN \| Hungary HU | 4 | none | Countries only |
| 157 | India IN \| Thailand TH | 4 | none | Countries only |
| 158 | India IN \| Malaysia MY | 4 | none | Countries only |
| 159 | Malaysia MY \| Greece GR \| India IN | 4 | none | Countries only |
| 160 | Canada CA \| United States US \| India IN \| Italy IT \| Germany DE | 4 | none | Countries only |
| 161 | Malaysia MY \| India IN \| Singapore SG | 4 | none | Countries only |
| 162 | Finland FI \| France FR \| India IN | 4 | none | Countries only |
| 163 | Shillong, IN IN | 3 | Shillong | Meghalaya city |
| 164 | Ernakulam, IN IN | 4 | none | District or urban area |
| 165 | Bhavnagar, IN IN | 3 | Bhavnagar | Gujarat city |
| 166 | Jabalpur, Madhya Pradesh, IN IN | 3 | Jabalpur | MP city |
| 167 | Satara, Maharashtra, India IN | 3 | Satara | Maharashtra city |
| 168 | Udaipur, Rajasthan, India IN | 3 | Udaipur | Rajasthan city |
| 169 | Anand, Gujarat, India IN | 3 | Anand | Gujarat city |
| 170 | Amaravathi, Andhra Pradesh, India IN | 3 | Amaravati | Andhra Pradesh spelling |
| 171 | Karnal, Haryana, India IN | 3 | Karnal | Haryana city |
| 172 | Kalyan, Maharashtra, India IN | 3 | Kalyan | Maharashtra city |
| 173 | Ammapettai Thanjavur District, Tamil Nadu, India IN | 3 | Ammapettai | Town before district |
| 174 | Bhim, Rajasthan, India IN | 3 | Bhim | Rajasthan town |
| 175 | Zaheerabad, Zaheerabad-AD, IN IN | 3 | Zaheerabad | Repeated town |
| 176 | Godda, Jharkhand, India IN | 3 | Godda | Jharkhand town |
| 177 | Korba, Chhattisgarh, India IN | 3 | Korba | Chhattisgarh city |
| 178 | Tamnar, Chhattisgarh, India IN | 3 | Tamnar | Chhattisgarh settlement |
| 179 | Robertsganj, Uttar Pradesh, India IN | 3 | Robertsganj | UP town |
| 180 | Ambikapur, Chhattisgarh, India IN | 3 | Ambikapur | Chhattisgarh city |
| 181 | Kheda, Gujarat, India IN | 3 | Kheda | Gujarat town |
| 182 | ROCHESTER | 4 | none | Foreign place |
| 183 | Meerut, Uttar Pradesh, India IN | 3 | Meerut | UP city |
| 184 | Chhatrapati Sambhajinagar, Maharashtra, India IN | 1 | Aurangabad | Renamed city |
| 185 | Dhamara Marine, Odisha, India IN | 3 | Dhamara | Odisha port |
| 186 | Anantapur, Andhra Pradesh, India IN | 3 | Anantapur | Andhra Pradesh city |
| 187 | Gangadhara Nellore, Andhra Pradesh, India IN | 3 | Gangadhara Nellore | Full place name |
| 188 | Jabalpur, Madhya Pradesh, India IN | 3 | Jabalpur | MP city |
| 189 | Chittaurgarh, Rajasthan, India IN | 3 | Chittorgarh | Alternate spelling |
| 190 | Bhilwara, Rajasthan, India IN | 3 | Bhilwara | Rajasthan city |
