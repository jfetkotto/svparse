// lrm: 19.3
// expect: error
// kind: semantic
// error-line: 6
module m;
  covergroup cg; coverpoint nosuch; endgroup
endmodule
