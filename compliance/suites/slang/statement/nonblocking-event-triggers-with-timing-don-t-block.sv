
module m;
    logic a, b, clk;
    event e;

    always_ff @(posedge clk) begin
        a <= b;
        ->> #1 e;
        ->> @(b) e;
    end

    always_comb begin
        a = b;
        ->> #1 e;
    end

    final ->> #1 e;

    function void f();
        ->> #1 e;
    endfunction

    task automatic t;
        automatic int d = 1;
        ->> #d e;
        ->> @(d) e;
    endtask
endmodule
