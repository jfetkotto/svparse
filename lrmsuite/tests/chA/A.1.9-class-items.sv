// lrm: A.1.9
// expect: pass
// A class holds qualified properties, typedefs, parameters, pure virtual
// methods, constraints, covergroups, a constructor and nested classes.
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
