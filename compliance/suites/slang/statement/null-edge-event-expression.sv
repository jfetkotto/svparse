
module m(input a);
    property p;
        @(posedge null) a;
    endproperty
    assert property (p);

    always @(negedge null iff a) begin end
endmodule
