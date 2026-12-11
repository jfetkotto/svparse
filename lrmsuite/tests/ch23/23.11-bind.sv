// lrm: 23.11
// expect: pass
module target (input logic a); endmodule
module extra (input logic a); endmodule
module top;
  logic x;
  target t (.a(x));
endmodule
bind target extra e (.a(a));
bind top.t extra e3 (.a(a));
