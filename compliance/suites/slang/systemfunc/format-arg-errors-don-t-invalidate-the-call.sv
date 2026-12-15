
module m;
  string s;
  int arr[2];
  function automatic string f;
    $display(arr);
    return $sformatf("%t %d", s);
  endfunction
endmodule
