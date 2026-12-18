// lrm: 19.6.1 19.6
// expect: pass
// Cross bins are defined with binsof selections.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    cb: coverpoint b { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    x: cross ca, cb { bins lolo = binsof(ca.lo) && binsof(cb.lo); }
  endgroup
  cg c = new;
endmodule
