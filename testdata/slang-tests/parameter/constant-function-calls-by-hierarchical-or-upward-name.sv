
package pkg;
    function automatic int pf(int a); return a + 30; endfunction
endpackage

interface I;
    function automatic int ifn(int a); return a + 40; endfunction
endinterface

module top;
    function automatic int f(int a); return a + 10; endfunction
    child c();
    localparam int P1 = c.cf(1);

    I i();
    viaport v(i);
endmodule

module child;
    function automatic int cf(int a); return a + 20; endfunction
    localparam int P2 = top.f(1);
    localparam int P3 = f(2);
    localparam int P4 = pkg::pf(1);
    localparam int P5 = cf(1);
endmodule

module viaport(I i);
    localparam int P6 = i.ifn(1);
endmodule
