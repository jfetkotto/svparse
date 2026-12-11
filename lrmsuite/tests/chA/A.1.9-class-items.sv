// lrm: A.1.9 A.1.10 A.1.11
// expect: pass
virtual class Base #(type T = int);
  protected T v;
  local int l;
  static int s;
  const int c = 1;
  rand int r;
  randc bit [1:0] rc;
  typedef int ti;
  parameter int P = 1;
  localparam int L = 2;
  pure virtual function void pf();
  pure virtual task pt();
  constraint k { r > 0; }
  covergroup cg; endgroup
  function new(); endfunction
  class Inner; endclass
endclass
interface class IC; pure virtual function void f(); endclass
class D extends Base implements IC;
  virtual function void f(); endfunction
  virtual function void pf(); endfunction
  virtual task pt(); endtask
endclass
package pk0; endpackage
package pk;
  class C; endclass
  function void f(); endfunction
  task t; endtask
  parameter int P = 1;
  localparam int L = 1;
  typedef int ti;
  import pk0::*;
  export *::*;
  let l = 1;
  sequence s; 1; endsequence
  covergroup cg; endgroup
endpackage
