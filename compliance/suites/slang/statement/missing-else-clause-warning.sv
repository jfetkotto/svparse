
module m;
    logic a;
    logic b;
    initial begin
        // Warn: likely meant "end else if".
        if (a) begin
        end if (b) begin
        end

        // No warning: next if starts on its own line.
        if (a) begin
        end
        if (b) begin
        end

        // No warning: previous if has an else clause.
        if (a) begin
        end else begin
        end if (b) begin
        end
    end
endmodule
