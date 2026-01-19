#include <iostream>
#include <sstream>
#include <thread>
#include <mutex>
#include <cstring>
#include <sys/socket.h>
#include <netinet/in.h>
#include <unistd.h>
#include "database.h"
#include "insert.h"
#include "select.h"
#include "delete.h"

using namespace std;

mutex globalMutex;

void handleClient(int clientSocket, Database* database) {
    string welcomeMessage = "Подключение к серверу успешно!\nВведите SQL команды (INSERT, SELECT, DELETE) или 'выход' для выхода.\n";
    send(clientSocket, welcomeMessage.c_str(), welcomeMessage.length(), 0);
    
    char inputBuffer[4096];
    
    while (true) {
        memset(inputBuffer, 0, sizeof(inputBuffer));
        int bytesRead = read(clientSocket, inputBuffer, sizeof(inputBuffer) - 1);
        
        if (bytesRead <= 0) {
            break;
        }
        
        string clientCommand(inputBuffer, bytesRead);
        size_t endPos = clientCommand.find_last_not_of("\n\r");
        if (endPos != string::npos) {
            clientCommand = clientCommand.substr(0, endPos + 1);
        }
        
        string serverResponse;
        
        {
            lock_guard<mutex> lock(globalMutex);
            
            if (clientCommand.find("выход") == 0) {
                serverResponse = "Сессия завершается...\n";
                send(clientSocket, serverResponse.c_str(), serverResponse.length(), 0);
                break;
            } else if (clientCommand.find("INSERT") == 0) {
                processInsert(clientCommand, *database);
                serverResponse = "Команда INSERT выполнена\n";
            } else if (clientCommand.find("SELECT") == 0) {
                stringstream outputStream;
                streambuf* oldBuffer = cout.rdbuf();
                cout.rdbuf(outputStream.rdbuf());
                processSelect(clientCommand, *database);
                cout.rdbuf(oldBuffer);
                serverResponse = outputStream.str();
            } else if (clientCommand.find("DELETE") == 0) {
                processDelete(clientCommand, *database);
                serverResponse = "Команда DELETE выполнена\n";
            } else {
                serverResponse = "НЕУДАЧА! Неизвестная команда\n";
            }
        }
        
        send(clientSocket, serverResponse.c_str(), serverResponse.length(), 0);
    }
    
    close(clientSocket);
}

int main() {
    Database* database = new Database();
    loadConfig(*database, "schema.json");
    createFilesAndFolders(*database);
    
    cout << "Сервер запускается..." << '\n';
    
    int mainSocket = socket(AF_INET, SOCK_STREAM, 0);
    if (mainSocket == -1) {
        cout << "НЕУДАЧА! Ошибка создания сокета" << '\n';
        delete database;
        return 1;
    }
    
    int opt = 1;
    setsockopt(mainSocket, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));
    
    sockaddr_in serverConfig;
    memset(&serverConfig, 0, sizeof(serverConfig));
    serverConfig.sin_family = AF_INET;
    serverConfig.sin_addr.s_addr = INADDR_ANY;
    serverConfig.sin_port = htons(7432);
    
    if (bind(mainSocket, (struct sockaddr*)&serverConfig, sizeof(serverConfig)) < 0) {
        cout << "НЕУДАЧА! Ошибка привязки сокета" << '\n';
        close(mainSocket);
        delete database;
        return 1;
    }
    
    if (listen(mainSocket, 110) < 0) {
        cout << "НЕУДАЧА! Ошибка прослушивания" << '\n';
        close(mainSocket);
        delete database;
        return 1;
    }
    
    cout << "Ожидание клиентских подключений..." << '\n';
    
    while (true) {
        sockaddr_in clientConfig;
        socklen_t clientConfigSize = sizeof(clientConfig);
        int clientSocket = accept(mainSocket, (struct sockaddr*)&clientConfig, &clientConfigSize);
        
        if (clientSocket < 0) {
            continue;
        }
        
        cout << "Новое соединение установлено" << '\n';
        
        thread clientThread(handleClient, clientSocket, database);
        clientThread.detach();
    }
    
    close(mainSocket);
    delete database;
    return 0;
}