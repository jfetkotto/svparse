
module test(input clk, a, b, c);

   program tst;
      initial begin
         # 200ms;
         expect( @(posedge clk) a ##1 b ##1 c ) else $error( "expect failed" );
      end
   endprogram

   integer data;

   task automatic wait_for( integer value, output bit success );
      wait (!success) #10 value = 1;
      expect( ##[1:10] data == value ) success = 1;
         else success = 0;
   endtask

   initial begin
      bit ok;
      wait_for( 23, ok );  // wait for the value 23
      // ...
   end

endmodule
