
module m;
    localparam int foo = bar();

    function int bar;
        return pkg::baz;
    endfunction
endmodule

package pkg;
    parameter int baz = 3;
endpackage
