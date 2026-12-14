
module m #(parameter int i);
    $static_assert(i < 10);
endmodule

module p #(parameter int i)(input logic foo []);
    q q1(foo);
endmodule

module q(logic foo []);
endmodule

module n;
    if (1) begin
        m #(4) m1();
    end
    else begin
        m #(20) m1();
    end
endmodule

module unused #(parameter int baz);
    $static_assert(baz < 10);
    $info("%d", baz);
endmodule
