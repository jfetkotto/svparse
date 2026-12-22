// lrm: 13.5
// expect: pass
// Each call names a task, a function or a method (Syntax 13-3: tf_call,
// method_call, system_tf_call, randomize_call), or instantiates a let or a
// sequence, through every kind of name a call may take: local, recursive,
// hierarchical, package and class scoped, through an interface port, a class
// handle, this and super, and the built-in methods of arrays, strings and
// enums.
interface ifc;
  int n;
  task t(int a); n = a; endtask
  function int f(int a); return a; endfunction
  modport mp (import t, import f, output n);
endinterface
package p;
  function int pf(int a); return a + 1; endfunction
endpackage
virtual class B;
  pure virtual function int vm(int a);
  function int bm(int a); return a; endfunction
endclass
class C extends B;
  int cv;
  static function int sm(int a); return a; endfunction
  virtual function int vm(int a); return super.bm(a) + this.bm(a); endfunction
  function int m(int a); return vm(a) + bm(a) + cv; endfunction
endclass
module child (ifc.mp i);
  function int f(int a); return a; endfunction
  int r;
  initial begin
    i.t(1);
    r = i.f(1);
  end
endmodule
module top;
  ifc u ();
  child o (u);
  child arr [2] (u);
  if (1) begin : g
    function int gf(int a); return a; endfunction
  end
  int v, q [$];
  string s;
  typedef enum {A, B} e_t;
  e_t e;
  C h = new;
  logic clk;
  sequence sq(a); a; endsequence
  assert property (@(posedge clk) sq(v));
  let lt(a) = a + 1;
  function automatic int fact(int n); return n <= 1 ? 1 : n * fact(n - 1); endfunction
  task tk(int a); v = a; endtask
  function void vf(int a); v = a; endfunction
  initial begin
    tk(1);
    vf(1);
    v = fact(3) + lt(1) + o.f(1) + arr[1].f(1) + g.gf(1) + p::pf(1) + C::sm(1) + h.m(1) + h.vm(1);
    v = q.size() + s.len() + e.next();
    void'(h.randomize());
    void'(std::randomize(v));
    $display(v);
  end
endmodule
