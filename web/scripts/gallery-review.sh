#!/usr/bin/env bash
# Keep originals and put corresponding reference, dark and light captures together.
set -euo pipefail
cd test-results/landing-v2-gallery
mkdir -p review
for width in 390 820 1366 1920; do
  files=()
  for name in hero ring numbers product how-{collect,merge,match,apply} features band roles faq close footer; do
    files+=(sections/"$width"-{mock,dark,light}/"$name".png)
  done
  montage "${files[@]}" -tile 6x7 -geometry '240x300+2+2' review/landing-"$width".jpg
  montage landing/full-"$width"x*-{mock,dark,light}.png -tile 3x1 -geometry '300x2000+2+2' review/full-"$width".jpg
done
for width in 390 1440; do
  files=()
  for name in signin signin-error signin-2fa forgot reset-code reset-password signup google details code twostep recovery done; do
    files+=(mock/"$width"/"$name".png accounts/"$width"-{dark,light}/"$name".png)
  done
  montage "${files[@]}" -tile 6x7 -geometry '260x340+2+2' review/account-"$width".jpg
  montage accounts/"$width"-*/{*busy,taken,strength-*,wrong-code,qr,recovery-empty,saved}.png -tile 6x4 -geometry '250x340+2+2' review/states-"$width".jpg
done
montage landing/sec-*.png -tile 5x -geometry '250x300+2+2' review/other.jpg
for width in 390 1440; do
  files=()
  for pair in signup:checking signup:available details:details-mismatch details:details-name details:details-weak code:resend-enabled signin-2fa:wrong-factor signin:account_unavailable signin:unavailable; do
    files+=(mock/"$width"/"${pair%:*}".png accounts/"$width"-{dark,light}/"${pair#*:}".png)
  done
  montage "${files[@]}" -tile 6x5 -geometry '300x420+2+2' review/feedback-"$width".jpg
done
for mode in jsoff reduced; do
  files=()
  for width in 390 820 1366 1920; do
    files+=(sections/"$width"-mock/hero.png landing/hero-"$mode"-"$width"x*-{dark,light}.png)
  done
  montage "${files[@]}" -tile 3x4 -geometry '420x420+2+2' review/hero-"$mode".jpg
done
