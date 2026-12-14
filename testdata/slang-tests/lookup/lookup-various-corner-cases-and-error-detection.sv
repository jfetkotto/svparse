
interface I;
endinterface

module m;
    struct { int asdf; } asdf;

    if (1) begin : block
        int foobar;
    end

    int foo = 4;
    int j = foo #(5).bar;
    int k = block.foobar #(5);
    int l = asdf.asdf #(5);

    genvar g;
    int m = g.foo;

    class C;
        int asdf;
    endclass

    int n = C[3]::foo::bar;
    int o = C::asdf::bar;
    int p = C #(5)::bar;
    int q = C::$bar;

    class G #(int i);
    endclass

    int r = G#()::foo;
    int s = $foo;

    import p::*;
    int t = unknown;

    localparam int u = $root.m.block.foobar;

    I iface();
    localparam int v = iface.bar;

endmodule
