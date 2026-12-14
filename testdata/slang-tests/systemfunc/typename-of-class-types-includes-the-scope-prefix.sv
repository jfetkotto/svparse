
package P;
    class C; endclass
    class D #(int N = 1); endclass
endpackage

module top;
    class MC; endclass
    P::C c;
    MC mc;
    P::D#(3) d;

    localparam string s1 = $typename(c);
    localparam string s2 = $typename(mc);
    localparam string s3 = $typename(d);
endmodule
