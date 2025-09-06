package node

import (
	response2 "DistributedLab4/response"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
)

type Node struct {
	ID        string
	Address   string
	Neighbors []string
	Data      map[string]string
}

func NewNode(id, address string, neighbors []string) *Node {
	return &Node{
		ID:        id,
		Address:   address,
		Neighbors: neighbors,
		Data:      make(map[string]string),
	}
}

func (n *Node) saveDataToFile() {
	file, err := os.OpenFile("data.json", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Error saving data:", err)
		return
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	err = encoder.Encode(n.Data)
	if err != nil {
		fmt.Println("Error encoding data:", err)
	}
}

func (n *Node) loadDataFromFile() {
	file, err := os.Open("data.json")
	if err != nil {
		fmt.Println("No existing data found")
		return
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&n.Data)
	if err != nil {
		fmt.Println("Error decoding data:", err)
	}
}

func (n *Node) FindSuccessor(key string) string {
	hashedKey := HashKey(key)
	nodeRing := append(n.Neighbors, n.Address)

	nodeHashMap := make(map[string]string)
	for _, node := range nodeRing {
		nodeHash := HashKey(node)
		nodeHashMap[nodeHash] = node
	}

	nodeHashes := make([]string, 0, len(nodeHashMap))
	for nodeHash := range nodeHashMap {
		nodeHashes = append(nodeHashes, nodeHash)
	}
	sort.Strings(nodeHashes)

	for _, nodeHash := range nodeHashes {
		if hashedKey <= nodeHash {
			return nodeHashMap[nodeHash]
		}
	}

	return nodeHashMap[nodeHashes[0]]
}

func (n *Node) ForwardRequest(method, url string, data interface{}) (int, []byte, error) {
	jsonValue, _ := json.Marshal(data)
	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonValue))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(resp.Body)

	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body, nil
}

func (n *Node) HandlePut(w http.ResponseWriter, r *http.Request) {
	var block Block
	err := json.NewDecoder(r.Body).Decode(&block)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	successor := n.FindSuccessor(block.Key)
	if successor == n.Address {
		n.Data[block.Key] = block.Value
		n.saveDataToFile()
		response := response2.Response{
			Status:  "success",
			Address: n.Address,
		}
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(response)
		if err != nil {
			return
		}
	} else {
		url := fmt.Sprintf("http://%s/put", successor)
		statusCode, _, err := n.ForwardRequest("POST", url, block)
		if err != nil {
			http.Error(w, err.Error(), statusCode)
		} else {
			response := response2.Response{
				Status:  "success",
				Address: successor,
			}
			w.Header().Set("Content-Type", "application/json")
			err := json.NewEncoder(w).Encode(response)
			if err != nil {
				return
			}
		}
	}
}

func (n *Node) HandleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	successor := n.FindSuccessor(key)
	if successor == n.Address {
		value, exists := n.Data[key]
		if !exists {
			http.Error(w, "Key not found", http.StatusNotFound)
			return
		}
		response := response2.GetResponse{
			Value:   value,
			Address: n.Address,
		}
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(response)
		if err != nil {
			return
		}
	} else {
		url := fmt.Sprintf("http://%s/get?key=%s", successor, key)
		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}(resp.Body)

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var remoteResponse response2.GetResponse
		err = json.Unmarshal(body, &remoteResponse)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		remoteResponse.Address = successor
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(remoteResponse)
		if err != nil {
			return
		}
	}
}

func (n *Node) HandleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	successor := n.FindSuccessor(key)
	if successor == n.Address {
		delete(n.Data, key)
		n.saveDataToFile()
		response := response2.Response{
			Status:  "success",
			Address: n.Address,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	} else {
		url := fmt.Sprintf("http://%s/delete?key=%s", successor, key)
		req, err := http.NewRequest("DELETE", url, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), resp.StatusCode)
			return
		}
		defer resp.Body.Close()
		response := response2.Response{
			Status:  "success",
			Address: successor,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

func (n *Node) HandleCheck(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	successor := n.FindSuccessor(key)
	if successor == n.Address {
		_, exists := n.Data[key]
		if !exists {
			http.Error(w, "Key not found", http.StatusNotFound)
			return
		}
		response := response2.Response{
			Status:  "found",
			Address: n.Address,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	} else {
		url := fmt.Sprintf("http://%s/check?key=%s", successor, key)
		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer func(Body io.ReadCloser) {
			err := Body.Close()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}(resp.Body)
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Key not found", resp.StatusCode)
		} else {
			response := response2.Response{
				Status:  "found",
				Address: successor,
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}
	}
}
func HashKey(key string) string {
	h := sha1.New()
	h.Write([]byte(key))
	return hex.EncodeToString(h.Sum(nil))
}
