
module m;
    ; // slang lint_waive empty-member
    ; // warn
    // slang lint_waive empty-member

    // other comment
    ; // hidden
    ; // warn
    /* slang lint_waive -Wempty-member */ ;
    ; // warn
    int i = 3.4; // slang lint_waive empty-member, constant-conversion because reasons
    int j = 3.4; // warn
    // slang lint_off empty-member
    ; // slang lint_waive empty-member
    ; // hidden
    // slang lint_save
    // slang lint_on empty-member
    ; // warn
    // slang lint_waive empty-member
    /* slang lint_restore */ ;
    ; // hidden
    // slang lint_waive foo-bar
    ;
    // slang lint_on empty-member
    // slang lint_waive empty-member
    /* multi
       line */ /* another */

    ; // hidden
    ; // warn
endmodule
// slang lint_waive empty-member