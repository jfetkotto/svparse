// lrm: 22.14
// expect: error
// kind: syntax
// error-line: 7
// `begin_keywords may appear only outside a design element.
module m;
`begin_keywords "1800-2023"
endmodule
