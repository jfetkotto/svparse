
module Top #(parameter int MODE = 1, parameter int N = 3)();
    // if-generate
    if (MODE == 1) begin : if_true
        int a;
    end
    else begin : if_false
        int b;
    end

    // case-generate
    case (MODE)
        1, 2: begin : case_item_lo
            int c;
        end
        default: begin : case_default
            int d;
        end
    endcase

    // loop-generate with external genvar
    genvar g;
    for (g = 0; g < N; g = g + 1) begin : loop_arr
        int e;
    end
endmodule
