
package p;
    localparam int Scale = 3;
    function automatic int sum(int n);
        int s = 0;
        for (int i = 0; i < n; i++) s += i * Scale;
        return s;
    endfunction
    function automatic real inv(real x);
        real r = 0.0;
        for (int i = 0; i < 100; i++) r = 1.0 / x;
        return r;
    endfunction
endpackage

module leaf #(parameter int N = 1, parameter real X = 1.0);
    localparam int S = p::sum(N);
    localparam int T = p::sum(N) + p::sum(N);
    localparam real I = p::inv(X);
endmodule

module top;
    leaf #(.N(100), .X(0.0)) a();
    leaf #(.N(100), .X(-0.0)) b();
    leaf #(.N(200)) c();
    for (genvar g = 0; g < 4; g++) begin : gen
        leaf #(.N(100)) d();
    end
endmodule
