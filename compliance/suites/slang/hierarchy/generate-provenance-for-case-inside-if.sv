
module Top #(parameter int A = 1, parameter int MODE = 1)();
    if (A == 1) begin : wrapper
        case (MODE)
            1, 2: begin : m1 end
            default: begin : md end
        endcase
    end
endmodule
