// lrm: A.2
// expect: pass
module m;
  parameter P = 1;
  localparam L = 2;
  wire w;
  logic [3:0] v;
  typedef int t;
  function int f(int a); return a; endfunction
  task t2; endtask
  genvar g;
endmodule
