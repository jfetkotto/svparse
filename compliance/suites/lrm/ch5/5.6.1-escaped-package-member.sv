// lrm: 5.6.1 26.3
// expect: pass
// A package member declared escaped or plain is found by either spelling,
// through a wildcard import, an explicit import or a package scope, and an
// escaped package name names the package.
package p;
  localparam int \foo = 1;
  localparam int plain = 2;
  typedef logic [3:0] \T ;
  function int \fn (); return 4; endfunction
endpackage
package \q ;
  localparam int z = 8;
endpackage
module m;
  import p::*;
  import q::\z ;
  T t1;
  \T t2;
  if (foo + \plain + p::\foo + \p ::plain != 6) $error("package members");
  if (z != 8 || \q ::z != 8 || q::\z != 8) $error("escaped package");
  if ($bits(t1) != 4 || $bits(t2) != 4) $error("escaped typedef");
  int x;
  initial x = fn() + \fn () + p::\fn ();
endmodule
