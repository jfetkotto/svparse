
package pk;
    function automatic int f(int x);
        return x + 1;
    endfunction
endpackage

module adder #(parameter W = 8) ();
endmodule

module top;
    function automatic int tf(int x);
        return x * 2;
    endfunction
    adder a1 ();
    adder a2 ();
    adder a3 ();
    adder a4 ();
endmodule

config cfg;
    localparam int L = 5;
    design top;
    instance top.a1 use #(.W(pk::f(3)));
    instance top.a2 use #(.W(top.tf(3)));
    instance top.a3 use #(.W($clog2(300)));
    instance top.a4 use #(.W(L));
endconfig
