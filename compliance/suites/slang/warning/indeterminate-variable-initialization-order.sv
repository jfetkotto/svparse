
package p;
    int i = 1;
endpackage

int h = 1;

module m(input int port);
    import p::*;
    int j = port;
    int k = i;
    int l = h;
    wire integer m;
    int n = m;
endmodule
