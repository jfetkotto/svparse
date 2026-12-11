// lrm: A.2.6 A.2.7 A.2.8
// expect: pass
module m;
  function int f1; return 1; endfunction
  function int f2(); return 1; endfunction
  function automatic int f3(input int a, int d = 1); return a; endfunction
  function static void f4; endfunction
  function logic [3:0] f5(logic [3:0] a); return a; endfunction
  function void f6(output int a, inout int b); endfunction
  function f7; f7 = 1'b0; endfunction
  function int f8;
    input int a;
    int local_v;
    local_v = a;
    return local_v;
  endfunction : f8
  function int f9(); return 1; endfunction
  task t1; endtask
  task t2(); endtask
  task automatic t3(input int a, output int b); b = a; endtask
  task static t4; endtask
  task t5; input int a; output int b; b = a; endtask : t5
  function void f10(); int a; automatic int b; static int c; const int d = 1; var int e; endfunction
  function void f11(); typedef int ti; ti x; parameter P = 1; localparam L = 2; import pk::*; endfunction
endmodule
package pk; endpackage
