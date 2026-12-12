// lrm: A.2.8
// expect: pass
// A block declares variables with a lifetime or const, typedefs,
// parameters and imports before its statements.
package pk; endpackage
module m;
  function void f();
    int a;
    automatic int b;
    static int c;
    const int d = 1;
    var int e;
    typedef int ti;
    ti x;
    parameter P = 1;
    localparam L = 2;
    import pk::*;
  endfunction
endmodule
