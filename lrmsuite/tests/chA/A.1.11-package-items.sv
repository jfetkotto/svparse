// lrm: A.1.11
// expect: pass
// A package holds classes, subroutines, parameters, typedefs, imports,
// exports, lets, sequences and covergroups.
package pk0; int x; endpackage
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
