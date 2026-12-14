
class formatter #(type T = string);
  typedef T U;
  static function string render(T value, U value2, bit as_time);
    if (as_time) return $sformatf("%0t %0t", value, value2);
    $display(value);
    return $sformatf("%s", value);
  endfunction
endclass

module n #(type T = string, parameter T p = "hello");
  $info("%t", p);
endmodule

module top;
  typedef int arr_t[2];
  string text;
  arr_t arr;
  initial begin
    text = formatter#(string)::render("hello", "world", 0);
    text = formatter#(time)::render($time, 0, 1);
    text = formatter#(arr_t)::render(arr, arr, 0);
  end

  n n1();
endmodule
