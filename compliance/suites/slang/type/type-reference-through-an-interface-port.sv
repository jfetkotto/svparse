
interface I;
    logic [17:1] foo;
endinterface

module m(I i);
    var type(i.foo) asdf = 1;
endmodule

module top;
    I i();
    m u(i);
endmodule
