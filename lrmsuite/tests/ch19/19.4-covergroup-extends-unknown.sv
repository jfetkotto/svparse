// lrm: 19.4.1
// expect: error
// kind: semantic
module m;
  class E; covergroup extends nosuch; endgroup endclass
endmodule
