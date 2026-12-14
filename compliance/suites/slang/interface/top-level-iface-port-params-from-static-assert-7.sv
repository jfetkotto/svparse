
interface my_if #(localparam int MY_PARAM = 1);
    logic [MY_PARAM-1:0] data;
endinterface
module test_module(my_if my_if, output logic out);
    $static_assert(my_if.MY_PARAM == 2);
    assign out = my_if.data[1];
endmodule
