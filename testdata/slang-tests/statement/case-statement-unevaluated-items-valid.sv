
module m #(parameter int n = 4, parameter type T = logic[3:0]);
    logic [n:1] v;
    T t;
    logic r;

    function automatic logic f(logic [n:1] q);
        case (n)
            4: return q[4] ^ q[3];
            5: return q[5] ^ q[3];
            default: return q[8] ^ q[6];
        endcase
    endfunction

    always_comb begin
        r = f(v);

        case (n)
            1, 2, 3: r = v[7];
            4, 5: r = v[n];
            default: r = v[8];
        endcase

        casez (n)
            32'b???1: r = v[5];
            default: r = v[4];
        endcase

        case (n) inside
            [5:6]: r = v[5];
            default: r = v[4];
        endcase

        case (n > 4)
            1'b1: begin
                automatic logic [3:0] u;
                u = v[5:2];
                r = u[0];
            end
            default: ;
        endcase

        case (type(T))
            type(logic[7:0]): r = t[7];
            type(logic[3:0]): r = t[3];
            default: ;
        endcase
    end
endmodule

module top;
    m m4();
    m #(5, logic[7:0]) m5();
endmodule
