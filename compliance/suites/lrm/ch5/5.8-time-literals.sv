// lrm: 5.8
// expect: pass
// A time literal is an unsigned number and a unit: s, ms, us, ns, ps or fs.
`timescale 1ns/1ps
module m;
  time t;
  realtime r;
  initial begin
    #2.1ns;
    #40ps;
    #1s; #1ms; #1us; #1ns; #1ps; #1fs;
    t = 1ns;
    r = 2.5us;
    #(1.5ns);
  end
endmodule
