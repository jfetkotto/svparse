
module foo;
    wire b;
    assert #0 (b);
    assume #0 (b);
    cover #0 (b);
endmodule
