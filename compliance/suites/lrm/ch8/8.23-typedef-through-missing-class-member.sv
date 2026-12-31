// lrm: 8.23 8.25
// expect: error
// kind: semantic
// error-line: 8
class pkt; typedef int t; endclass
class other; endclass
class driver #(type T=pkt);
  typedef T::t alias_t;
  function int bytes();
    localparam alias_t N=4;
    return N;
  endfunction
endclass
module top; driver #(other) d; endmodule
