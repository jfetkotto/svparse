
task t;
endtask

virtual class A;
    virtual function void g;
    endfunction

    pure virtual function void h;
endclass

class C extends A;
    function int f;
        return 0;
    endfunction

    function void g;
    endfunction

    function void h;
    endfunction

    function new;
    endfunction

    local function void i;
    endfunction
endclass

class D;
    function new; endfunction
endclass

module m;
    A a = C::new;
    initial a.g();
endmodule

import "DPI-C" function void dpi_func(int i);
