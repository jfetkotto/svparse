
package p;
    function automatic int f(int n);
        byte b;
        int s = 0;
        for (int i = 0; i < 100; i++) s += i;
        b = s + n;
        return b;
    endfunction
endpackage

module m;
    typedef enum int { A = p::f(10) } e;
    logic [p::f(10) + 200:0] x;
endmodule
