
package p;
    int a;

    sequence s;
        1;
    endsequence

    typedef int I;

    parameter p = 1;
    parameter type T = real;

    function void foo;
    endfunction
endpackage

package P;
    const logic [7:0] A = 8'b0000_0001;
endpackage

interface rules
    import P::*;
(
    input logic clk,
    input logic rst_b,
    input logic v,
    input logic [7:0] a
);
    label: assert property(@(posedge clk) disable iff (rst_b !== 1) v |-> a != A);
endinterface
