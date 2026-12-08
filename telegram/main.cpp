// pos-telegram: TDLib's JSON interface over stdin and stdout, one object per line. No logic and no logging: Personal OS
// (POSKernel/TelegramBridgeAdapter.swift) does everything. TDLib is under the Boost Software Licence.
#include <td/telegram/td_json_client.h>

#include <atomic>
#include <iostream>
#include <string>
#include <thread>

int main() {
  td_execute("{\"@type\":\"setLogVerbosityLevel\",\"new_verbosity_level\":0}");
  const int client = td_create_client_id();
  std::atomic<bool> done{false};
  std::thread reader([&] {
    while (!done) {
      if (const char *update = td_receive(1.0)) {
        std::cout << update << '\n' << std::flush;
      }
    }
  });
  // TDLib starts only once it has been asked something.
  td_send(client, "{\"@type\":\"getOption\",\"name\":\"version\"}");
  for (std::string line; std::getline(std::cin, line);) {
    if (!line.empty()) td_send(client, line.c_str());
  }
  td_send(client, "{\"@type\":\"close\"}");
  std::this_thread::sleep_for(std::chrono::seconds(2));
  done = true;
  reader.join();
  return 0;
}
