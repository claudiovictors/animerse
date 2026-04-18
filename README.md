<p align="center">
  <img src="assets/logo.svg" alt="AnimeVerse" width="500"/>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/claudiovictors/animerse" alt="Licença"></a>
  <img src="https://img.shields.io/github/stars/claudiovictors/animerse" alt="Estrelas">
  <img src="https://img.shields.io/github/last-commit/claudiovictors/animerse" alt="Último commit">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go" alt="Go">
  <img src="https://img.shields.io/badge/Linux-suportado-FCC624?logo=linux&logoColor=black" alt="Linux">
  <img src="https://img.shields.io/badge/macOS-suportado-000000?logo=apple" alt="macOS">
  <img src="https://img.shields.io/badge/Windows-suportado-0078D4?logo=windows" alt="Windows">
</p>

# AnimeVerse

Uma poderosa **TUI (Terminal User Interface)** desenvolvida em Go que transforma a forma como você busca, assiste e baixa animes diretamente do terminal. Com suporte a múltiplas fontes simultâneas e detecção automática dos melhores players disponíveis no seu sistema.

## Índice

- [Recursos](#recursos)
- [Pré-requisitos](#pré-requisitos)
- [Instalação](#instalação)
- [Como usar](#como-usar)
- [Navegação](#navegação)
- [Configuração](#configuração)
- [Licença](#licença)


## Pré-requisitos

### Para Assistir (pelo menos um):

| Player | Status | Recomendação |
|--------|--------|--------------|
| [mpv](https://mpv.io/) | ⭐⭐⭐ | Recomendado |
| [vlc](https://www.videolan.org/) | ⭐⭐ | Alternativa |
| [celluloid](https://celluloid-player.github.io/) | ⭐⭐ | Alternativa |

### Para Baixar (pelo menos um):

| Ferramenta | Status | Recomendação |
|-----------|--------|--------------|
| [yt-dlp](https://github.com/yt-dlp/yt-dlp) | ⭐⭐⭐ | Recomendado |
| [ffmpeg](https://ffmpeg.org/) | ⭐⭐ | Alternativa |

## Instalação

### Universal (Recomendado)

```bash
go install github.com/claudiovictors/animerse@latest
```

### 🐧 Linux

```bash
git clone https://github.com/claudiovictors/animerse.git
cd animerse
go build -o animeverse .
sudo mv animeverse /usr/local/bin/
animeverse --version
```

### 🍎 macOS

```bash
git clone https://github.com/claudiovictors/animerse.git
cd animerse
go build -o animeverse .
sudo mv animeverse /usr/local/bin/
animeverse --version
```

### 🪟 Windows

```bash
git clone https://github.com/claudiovictors/animerse.git
cd animerse
go build -o animeverse.exe .
# Adicione ao PATH do Windows se desejar usar globalmente
```

## Como usar

### Comandos Básicos

```bash
# Busca em todas as fontes
animeverse buscar "Naruto"

# Busca em fonte específica
animeverse buscar "One Piece" --fonte anilist

# Listar episódios
animeverse episodios "Bleach"

# Assistir com player automático
animeverse assistir "Demon Slayer"

# Assistir com player específico
animeverse assistir "Demon Slayer" --player mpv

# Baixar episódios
animeverse baixar "Naruto" --dir ~/Downloads

# Baixar com qualidade específica
animeverse baixar "Naruto" --dir ~/Downloads --qualidade 720p
```

### Exemplos Avançados

```bash
# Buscar e assistir imediatamente
animeverse buscar "Attack on Titan" && animeverse assistir "Attack on Titan"

# Baixar múltiplos episódios
animeverse baixar "Jujutsu Kaisen" --episodios 1-12 --dir ~/Animes

# Listar todas as fontes disponíveis
animeverse fontes

# Obter ajuda
animeverse --help
```

## Navegação

Use as seguintes teclas na interface TUI:

| Tecla | Ação |
|-------|------|
| ↑ / ↓ | Mover entre opções |
| ← / → | Navegar entre seções |
| Enter | Selecionar/Confirmar |
| q | Sair da aplicação |
| / | Buscar rápida |
| ESC | Cancelar/Voltar |

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se livre para abrir issues e pull requests.

```bash
# Fork o repositório
git clone https://github.com/seu-usuario/animerse.git
cd animerse

# Crie uma branch para sua feature
git checkout -b feature/minha-feature

# Commit suas mudanças
git commit -am 'Adiciona minha feature'

# Push para a branch
git push origin feature/minha-feature
```

## 📝 Licença

Este projeto está licenciado sob a [MIT License](LICENSE) - veja o arquivo LICENSE para detalhes.

<p align="center">
  <a href="https://github.com/claudiovictors/animerse">⭐ Deixe uma estrela se gostou!</a>
</p>