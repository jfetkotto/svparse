
module m(input chandle c1);
    chandle c2;
    always @(c2) begin end
    assign c2 = c1;

    union { chandle c3; } asdf;
endmodule
