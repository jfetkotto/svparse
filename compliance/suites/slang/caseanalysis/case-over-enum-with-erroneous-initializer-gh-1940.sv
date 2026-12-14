
module top;
    typedef enum logic [1:0] {
        S0 = 2'd0,
        S1 = 2'd1,
        S2 = 2'd2,
        S3 = i + 2'd3
    } state_t;

    state_t state;

    always_comb begin
        case (state)
            S0: state = S1;
            S1: state = S2;
            default: state = S0;
        endcase
    end
endmodule
