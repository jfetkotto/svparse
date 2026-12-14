
module ADDER #(parameter int OPTION = 1)(input [7:0] a, b);
    if (OPTION == 1) begin
        SUB sub1(.sum(add(a, b)));
        SUB sub2(add(a, b));
    end
    function automatic [7:0] add(input [7:0] x, y);
        add = x + y;
    endfunction
endmodule

module SUB(input [7:0] sum);
endmodule
