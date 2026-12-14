
module m #(parameter int count);
    for (genvar i = 0; i < count; i++) begin: asdf
        logic foo = 0;
    end

    wire i = asdf[0].foo;
endmodule

module n;
    m #(.count(2)) m1();
endmodule
