// lrm: 19.6.1.1 19.6
// expect: pass
// binsof selections combine with &&, || and !, and intersect narrows them.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    cb: coverpoint b { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    x: cross ca, cb {
      bins either = binsof(ca.hi) || binsof(cb.hi);
      bins not_lo = !binsof(ca.lo);
      bins few = binsof(ca) intersect {[0:3]};
    }
  endgroup
  cg c = new;
endmodule
