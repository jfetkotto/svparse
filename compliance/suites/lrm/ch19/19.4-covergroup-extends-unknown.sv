// lrm: 19.4.1
// expect: error
// kind: semantic
// error-line: 6
module m;
  class E; covergroup extends nosuch; endgroup endclass
endmodule
