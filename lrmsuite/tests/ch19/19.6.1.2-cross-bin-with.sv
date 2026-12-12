// lrm: 19.6.1.2 19.6
// expect: pass
// A cross bin may be narrowed by a with clause over the coverpoints.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a;
    cb: coverpoint b;
    x: cross ca, cb { bins diag = binsof(ca) with (ca == cb); }
  endgroup
  cg c = new;
endmodule
