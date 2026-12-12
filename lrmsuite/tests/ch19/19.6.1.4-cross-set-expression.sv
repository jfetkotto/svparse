// lrm: 19.6.1.4 19.6
// expect: pass
// A cross bin may be a set expression listing the tuples.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a;
    cb: coverpoint b;
    x: cross ca, cb { bins pairs = '{'{1, 2}, '{3, 4}}; }
  endgroup
  cg c = new;
endmodule
