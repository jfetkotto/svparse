
package p1;
  bit b;
endpackage

package p2;
  class c;
    import p1::*;
    int i;
    function void f;
      i = b ? 1 : 0;
    endfunction
  endclass
endpackage
