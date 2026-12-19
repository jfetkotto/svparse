// lrm: 5.6.1 9.3.4
// expect: pass
// An end label names the same identifier as its block or design element
// whichever of the two is escaped.
module \m1 ;
  initial begin : \blk
  end : blk
endmodule : m1
module m2;
  initial begin : blk2
  end : \blk2
endmodule : \m2
class \K ;
endclass : K
function int \ff (); return 1; endfunction : ff
