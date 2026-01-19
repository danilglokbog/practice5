#ifndef VECTOR_H
#define VECTOR_H
#include <string>
#include <cstring>
using namespace std;

template<typename T>
class Vector {
private:
    T* data;
    size_t capacity;
    size_t currentSize;

    void resize(size_t newCapacity) {
        if (newCapacity <= capacity) return;
        T* newData = new T[newCapacity];
        for (size_t i = 0; i < currentSize; i++) {
            newData[i] = data[i];
        }
        delete[] data;
        data = newData;
        capacity = newCapacity;
    }

public:
    Vector() : data(nullptr), capacity(0), currentSize(0) {
        capacity = 10;
        data = new T[capacity];
    }
    
    Vector(const Vector& other) : data(nullptr), capacity(0), currentSize(0) {
        capacity = other.capacity;
        currentSize = other.currentSize;
        data = new T[capacity];
        for (size_t i = 0; i < currentSize; i++) {
            data[i] = other.data[i];
        }
    }
    
    Vector& operator=(const Vector& other) {
        if (this != &other) {
            T* newData = new T[other.capacity];
            for (size_t i = 0; i < other.currentSize; i++) {
                newData[i] = other.data[i];
            }
            delete[] data;
            data = newData;
            capacity = other.capacity;
            currentSize = other.currentSize;
        }
        return *this;
    }
    
    ~Vector() {
        if (data != nullptr) {
            delete[] data;
            data = nullptr;
        }
    }
    
    void add(const T& value) {
        if (currentSize >= capacity) {
            resize(capacity * 2);
        }
        data[currentSize++] = value;
    }
    
    T& get(size_t index) {
        return data[index];
    }
    
    const T& get(size_t index) const {
        return data[index];
    }
    
    T& operator[](size_t index) {
        return data[index];
    }
    
    const T& operator[](size_t index) const {
        return data[index];
    }
    
    size_t getSize() const {
        return currentSize;
    }
    
    bool isEmpty() const {
        return currentSize == 0;
    }
    
    void clear() {
        currentSize = 0;
    }
};

#endif