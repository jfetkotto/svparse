// lrm: 6.6.7 6.7.2
// expect: pass
// A nettype names a data type, and may name a resolution function.
module m;
  typedef struct { real v; real i; } rpair_t;
  function automatic real rsum(input real drivers[]);
    rsum = 0.0;
    foreach (drivers[k]) rsum += drivers[k];
  endfunction
  nettype real rnet;
  nettype real rsumnet with rsum;
  nettype rsumnet alias_t;
  rnet a;
  rsumnet b, c;
  alias_t d;
  assign b = 1.5;
  assign b = 2.5;
endmodule
