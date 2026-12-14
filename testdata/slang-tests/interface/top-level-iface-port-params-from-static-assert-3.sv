
interface my_if #(parameter int MY_PARAM = 1);
    logic [MY_PARAM-1:0] data;
endinterface
module test_module(my_if my_if[3:2], output logic [1:0] out);
    $static_assert(my_if[2].MY_PARAM == 2);
    assign out[0] = my_if[2].data[1];
    assign out[1] = my_if[3].data[1];
endmodule
