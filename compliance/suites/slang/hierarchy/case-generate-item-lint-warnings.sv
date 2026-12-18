
typedef enum logic [1:0] {A, B, C} e_t;
module m #(parameter e_t P = A, parameter logic [3:0] Q = 2, parameter type T = int);
    case (Q)
        4'd1, 4'd1: begin : g1 end
        4'd2: begin : g2 end
        4'd2: begin : g3 end
        4'd3, 4'd3: begin : g4 end
        4'b1x00: begin : g5 end
        5'd17: begin : g6 end
        default: begin : g7 end
    endcase

    case (P)
        A: begin : h1 end
    endcase

    case (P)
        A: begin : i1 end
        default: begin : i2 end
    endcase

    case (P)
        A, B, C: begin : j1 end
    endcase

    case (type(T))
        type(int): begin : k1 end
        type(real): begin : k2 end
    endcase
endmodule
