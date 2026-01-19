#ifndef DHTABLE_H
#define DHTABLE_H

#include <string>
#include "vector.h"

using namespace std;

template<typename T>
class HashTable {
private:
    struct Hash {
        string key;
        T value;
        bool occupied;
        bool deleted;
        
        Hash() : occupied(false), deleted(false) {}
    };
    
    Hash* table;
    size_t capacity;
    size_t count;
    
    size_t firstHash(const string& key) const {
        size_t hash = 0;
        for (size_t i = 0; i < key.length(); i++) {
            hash = hash * 31 + key[i];
        }
        return hash % capacity;
    }
    
    size_t secondHash(const string& key) const {
        size_t hash = 0;
        for (size_t i = 0; i < key.length(); i++) {
            hash = hash * 37 + key[i];
        }
        return 1 + (hash % (capacity - 1));
    }
    
    void rehash() {
        size_t oldCapacity = capacity;
        Hash* oldTable = table;
        
        capacity = capacity * 2 + 1;
        table = new Hash[capacity];
        count = 0;
        
        for (size_t i = 0; i < oldCapacity; i++) {
            if (oldTable[i].occupied && !oldTable[i].deleted) {
                addInternal(oldTable[i].key, oldTable[i].value);
            }
        }
        
        delete[] oldTable;
    }
    
    void addInternal(const string& key, const T& value) {
        size_t index = firstHash(key);
        size_t step = secondHash(key);
        size_t attempts = 0;
        
        while (table[index].occupied && !table[index].deleted && table[index].key != key) {
            index = (index + step) % capacity;
            attempts++;
            if (attempts >= capacity) {
                return;
            }
        }
        
        if (!table[index].occupied || table[index].deleted) {
            count++;
        }
        
        table[index].key = key;
        table[index].value = value;
        table[index].occupied = true;
        table[index].deleted = false;
    }

public:
    HashTable(size_t startCapacity = 101) : table(nullptr), capacity(startCapacity), count(0) {
        table = new Hash[capacity];
    }
    
    ~HashTable() {
        if (table != nullptr) {
            delete[] table;
            table = nullptr;
        }
    }
    
    HashTable(const HashTable& other) : table(nullptr), capacity(other.capacity), count(other.count) {
        table = new Hash[capacity];
        for (size_t i = 0; i < capacity; i++) {
            table[i] = other.table[i];
        }
    }
    
    HashTable& operator=(const HashTable& other) {
        if (this != &other) {
            Hash* newTable = new Hash[other.capacity];
            for (size_t i = 0; i < other.capacity; i++) {
                newTable[i] = other.table[i];
            }
            delete[] table;
            table = newTable;
            capacity = other.capacity;
            count = other.count;
        }
        return *this;
    }
    
    void add(const string& key, const T& value) {
        if (count * 2 >= capacity) {
            rehash();
        }
        addInternal(key, value);
    }
    
    bool remove(const string& key) {
        size_t index = firstHash(key);
        size_t step = secondHash(key);
        size_t attempts = 0;
        
        while (table[index].occupied && attempts < capacity) {
            if (table[index].key == key && !table[index].deleted) {
                table[index].deleted = true;
                count--;
                return true;
            }
            index = (index + step) % capacity;
            attempts++;
        }
        
        return false;
    }
    
    T* find(const string& key) {
        size_t index = firstHash(key);
        size_t step = secondHash(key);
        size_t attempts = 0;
        
        while (table[index].occupied && attempts < capacity) {
            if (table[index].key == key && !table[index].deleted) {
                return &table[index].value;
            }
            index = (index + step) % capacity;
            attempts++;
        }
        
        return nullptr;
    }
    
    const T* find(const string& key) const {
        size_t index = firstHash(key);
        size_t step = secondHash(key);
        size_t attempts = 0;
        
        while (table[index].occupied && attempts < capacity) {
            if (table[index].key == key && !table[index].deleted) {
                return &table[index].value;
            }
            index = (index + step) % capacity;
            attempts++;
        }
        
        return nullptr;
    }
    
    bool contains(const string& key) const {
        return find(key) != nullptr;
    }
    
    Vector<string> getAllKeys() const {
        Vector<string> keys;
        for (size_t i = 0; i < capacity; i++) {
            if (table[i].occupied && !table[i].deleted) {
                keys.add(table[i].key);
            }
        }
        return keys;
    }
    
    size_t getCount() const {
        return count;
    }
    
    void clear() {
        for (size_t i = 0; i < capacity; i++) {
            table[i].occupied = false;
            table[i].deleted = false;
        }
        count = 0;
    }
};

#endif