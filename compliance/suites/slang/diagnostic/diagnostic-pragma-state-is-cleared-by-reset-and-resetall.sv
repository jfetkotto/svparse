
module m;
`pragma diagnostic ignore="-Wempty-member"
    ; // hidden
`pragma resetall
    ; // warn
`pragma diagnostic error="-Wempty-member"
`pragma reset diagnostic
    ; // warn
`pragma diagnostic push
`pragma diagnostic ignore="-Wempty-member"
`pragma reset diagnostic
    ; // warn
`pragma diagnostic pop
    ; // warn
`pragma diagnostic error="-Wempty-member"
`pragma reset protect
    ; // error
endmodule
