#!/bin/bash
# Step 1: Find the interview number by searching for the Blue Honda
export INTERVIEW_NUMBER=$(grep -r "Blue Honda" mystery/vehicles/ | grep -oE '[0-9]+')

# Step 2: Print the number
echo $INTERVIEW_NUMBER

# Step 3: Print the actual interview file content
cat mystery/interviews/interview-$INTERVIEW_NUMBER

# Step 4: Print the MAIN_SUSPECT environment variable
echo $MAIN_SUSPECT
