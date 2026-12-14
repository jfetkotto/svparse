
package std;
endpackage

module m;
    string s;

    localparam int i = foo();
    function int foo;
        automatic std::process p = process::self();
        return 1;
    endfunction
endmodule
