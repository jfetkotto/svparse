
class C;
    int p;
    function void m(); endfunction
endclass

module top;
    logic clk;
    bit a;
    C c = new;
    chandle ch;
    int x;
    function automatic int g(chandle h); return 1; endfunction
    task automatic t(input chandle h); endtask
    function void o(output int i); i = 1; endfunction

    covergroup cg with function sample(int v);
        coverpoint v;
    endgroup
    cg cg1 = new;

    property p1; int l; @(posedge clk) (a, l = c.p) ##1 a; endproperty
    property p2; int l; @(posedge clk) (a, l = g(ch)) ##1 a; endproperty
    property p3; int l; @(posedge clk) (a, l = x++) ##1 a; endproperty
    property p4; int l, k; @(posedge clk) (a, l = (k = 1)) ##1 a; endproperty
    property p5; @(posedge clk) (a, t(ch)) ##1 a; endproperty
    property p6; int l; @(posedge clk) (a, o(l)) ##1 a; endproperty

    // Legal.
    property q1; int l; @(posedge clk) (a, l = x, l++, l += 2) ##1 a; endproperty
    property q2; int l; @(posedge clk) (a, l = x) ##1 (a, cg1.sample(l)); endproperty
    property q3; @(posedge clk) (a, c.m()) ##1 a; endproperty

    assert property (p1);
    assert property (p2);
    assert property (p3);
    assert property (p4);
    assert property (p5);
    assert property (p6);
    assert property (q1);
    assert property (q2);
    assert property (q3);
endmodule
