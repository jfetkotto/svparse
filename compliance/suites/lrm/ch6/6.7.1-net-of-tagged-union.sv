// lrm: 6.7.1
// expect: pass
// A tagged union, packed or unpacked, whose members are all 4-state is a valid
// data type for a net.
module m;
  typedef union tagged { logic a; logic [3:0] b; } u_t;
  typedef union tagged packed { logic a; logic [3:0] b; } p_t;
  wire u_t w1;
  wire p_t w2;
endmodule
