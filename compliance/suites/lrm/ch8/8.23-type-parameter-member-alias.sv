// lrm: 8.23 8.25
// expect: pass
class pkt;
  typedef int t;
  localparam int WIDTH=8;
endclass
class driver #(type T=pkt);
  typedef T::t alias_t;
  function int bytes();
    localparam alias_t A=42;
    localparam int N=T::WIDTH/8;
    return A;
  endfunction
endclass
module top; driver #(pkt) d; endmodule
