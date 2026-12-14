
interface my_if #(parameter int P = 1, Q = 1);
    logic [P+Q-1:0] data;
endinterface
module test_module(my_if my_if, output logic out);
    $static_assert(my_if.P == 2);
    $static_assert(my_if.Q == 3);
    assign out = my_if.data[4];
endmodule
