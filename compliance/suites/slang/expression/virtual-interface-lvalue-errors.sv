
interface Foo;
    logic i;
    wire w;
    modport m(output i);
endinterface

module m;
    const virtual interface Foo d = null;
    initial begin
        d.w = 0;
    end
endmodule
