// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 8
// "The text specified for macro text shall not be split across" an identifier,
// a keyword or a number.
`define parvez ahmad
module f4_`parvez();
endmodule
