import SwiftUI

// PoC AREA mobile : spécification commune aux trois stacks, voir doc/mobile/benchmark/README.md.

struct Workflow: Codable, Identifiable {
    let id: String
    let name: String
    var enabled: Bool
    let lastRun: String?
}

@main
struct PocSwiftUIApp: App {
    var body: some Scene {
        WindowGroup { WorkflowsScreen() }
    }
}

struct WorkflowsScreen: View {
    @State private var serverUrl = "http://localhost:8080"
    @State private var workflows: [Workflow] = []
    @State private var loading = false
    @State private var error = false

    private func request(_ method: String, _ path: String, body: [String: Bool]? = nil) async throws -> Data {
        guard let url = URL(string: serverUrl + path) else { throw URLError(.badURL) }
        var req = URLRequest(url: url, timeoutInterval: 5)
        req.httpMethod = method
        if let body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONEncoder().encode(body)
        }
        let (data, res) = try await URLSession.shared.data(for: req)
        guard let http = res as? HTTPURLResponse, (200...299).contains(http.statusCode) else {
            throw URLError(.badServerResponse)
        }
        return data
    }

    private func load() async {
        loading = true
        error = false
        do {
            workflows = try JSONDecoder().decode([Workflow].self, from: await request("GET", "/workflows"))
        } catch {
            self.error = true
        }
        loading = false
    }

    private func toggle(_ index: Int, _ enabled: Bool) async {
        workflows[index].enabled = enabled
        do {
            _ = try await request("PUT", "/workflows/\(workflows[index].id)/enabled", body: ["enabled": enabled])
        } catch {
            workflows[index].enabled = !enabled
            self.error = true
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("title")
                .font(.title2.bold())
                .accessibilityAddTraits(.isHeader)
                .padding(.vertical, 16)
            HStack {
                TextField("serverLabel", text: $serverUrl)
                    .textFieldStyle(.roundedBorder)
                    .keyboardType(.URL)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                Button("load") { Task { await load() } }
                    .buttonStyle(.borderedProminent)
                    .frame(minHeight: 44)
            }
            if loading { ProgressView() }
            if error {
                Text("error").foregroundStyle(.red)
            }
            if workflows.isEmpty { Text("empty") }
            List(workflows.indices, id: \.self) { i in
                Toggle(isOn: Binding(
                    get: { workflows[i].enabled },
                    set: { v in Task { await toggle(i, v) } }
                )) {
                    VStack(alignment: .leading) {
                        Text(workflows[i].name).fontWeight(.semibold)
                        Text("lastRun \(workflows[i].lastRun ?? String(localized: "never"))")
                    }
                }
                .accessibilityLabel(Text("toggle \(workflows[i].name)"))
            }
            .listStyle(.plain)
        }
        .padding(16)
        .onChange(of: error) { _, failed in
            if failed { AccessibilityNotification.Announcement(String(localized: "error")).post() }
        }
    }
}
