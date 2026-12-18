
module m;
    int foo;
    int bar[];
    initial begin
        case (foo) matches
            .* &&& bar: begin end
        endcase
    end
endmodule
