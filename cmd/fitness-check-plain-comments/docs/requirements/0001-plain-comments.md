# 0001 Plain Comments

## Why

An issue number sends me to GitHub for a reason the comment should give. Too many comments hide the code.

## Measurement

code files whose comments give the reason in words

-

code files

## Requirements

1. A comment gives its reason in words
   1. GIVEN Developer has a code file
      1. WHEN a comment cites an issue number
         1. THEN the check fails naming the line
      2. WHEN a comment cites a decision or quotes a number
         1. THEN the check passes
2. Comments leave room for code
   1. GIVEN Developer has a code file
      1. WHEN comments fill over a quarter of its lines
         1. THEN the check fails naming the most it may keep
      2. WHEN the comments are four lines or a manual or in a settings file
         1. THEN the check passes
