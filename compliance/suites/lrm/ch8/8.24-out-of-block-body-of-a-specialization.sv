// lrm: 8.24, 8.25
// expect: pass
class c #(int N = 1);
  int a [N];
  extern function void f();
  extern task t();
endclass
function void c::f();
  int e [N] = '{1, 2, 3};
  a = '{2: 1, default: 0};
  a = e;
endfunction
task c::t();
  int z [N-2];
  z[0] = 1;
endtask
module m;
  c #(3) h = new;
endmodule
