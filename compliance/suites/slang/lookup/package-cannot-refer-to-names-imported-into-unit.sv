
package q;
    int y, z;
    function int g; return 1; endfunction
endpackage

import q::*;
import q::y;

package p;
    function int f();
        return z + y + g();
    endfunction
endpackage

package p2;
    import q::*;
    function int f();
        return z + y + g();
    endfunction
endpackage

module top;
    initial $display(p::f(), p2::f(), z);
endmodule
