// lrm: 6.7
// expect: pass
// A net of a user-defined net type may carry a delay: nettype_identifier
// [ delay_control ] list_of_net_decl_assignments.
module m;
  nettype real rnet;
  rnet #3 a;
  rnet #(2) b, c;
  rnet d;
  rnet #(1:2:3) e, f[2];
  rnet #1.5 g = 0.0;
endmodule
