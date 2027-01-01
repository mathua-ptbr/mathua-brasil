# Mathua Brasil

Aplicativo gratuito, offline e de código aberto para o estudo de matemática, abrangendo desde a *base escolar* até disciplinas do *ensino superior*.

Além dos conteúdos de matemática básica, inclui tópicos de Cálculo (I, II e III), Álgebra Linear, Equações Diferenciais, Análise Real e Complexa, Probabilidade e Estatística avançadas, Álgebra Abstrata, Otimização, Matemática Computacional e mais vinte outras áreas universitárias.

## O que o aplicativo oferece

- **Aulas em português brasileiro:** textos estruturados, exemplos resolvidos e visualizações interativas.
- **Exercícios com verificação simbólica:** permite responder com expressões matemáticas reais (frações, funções, derivadas, matrizes e expressões algébricas), com correção automática local.
- **Mapa de conhecimentos:** visualize dependências entre disciplinas e pré-requisitos de cada tópico.
- **Diagnóstico e plano de estudos:** identifique pontos que precisam de reforço antes de avançar para conteúdos mais avançados.
- **100% offline e privado:** funciona sem internet após a instalação, sem anúncios, sem telemetria e com todo o progresso armazenado localmente no aparelho.

## Baixar e instalar

Acesse a página de lançamentos para baixar o instalador mais recente:

**[Baixar Mathua Brasil (Releases)](https://github.com/mathua-ptbr/mathua-brasil/releases/latest)**

Disponível para:
- **Windows (x64):** instalador `.exe`
- **Android (`arm64-v8a`):** pacote `.apk`
- **Linux (Debian / Ubuntu):** pacote `.deb`
- **Linux (outras distribuições):** executável `.AppImage`

## Execução em servidor (em rede local)

Além dos aplicativos individuais para Windows, Android e Linux, o Mathua Brasil também pode ser executado como servidor web em uma máquina Linux a partir do código-fonte deste repositório (utilizando Go, Node.js para a compilação da interface e Python com SymPy para a verificação simbólica).

## Problemas e sugestões

Encontrou algum erro de tradução, inconsistência matemática ou problema na instalação?
Abra um relato na aba **[Issues](https://github.com/mathua-ptbr/mathua-brasil/issues)**.

## Para docentes e instituições

Para orientações sobre uso em disciplinas, laboratórios, privacidade e licenciamento de materiais, acesse:

**[Guia para professores e instituições](PARA_PROFESSORES.md)**

## Sobre contribuições de código

O **Mathua Brasil** é uma edição traduzida e finalizada para uso direto em português, baseada no projeto original [`chuma-beep/mathua`](https://github.com/chuma-beep/mathua). Contribuições de código, novos recursos e relatos do projeto original devem ser enviados em inglês ao repositório [`chuma-beep/mathua`](https://github.com/chuma-beep/mathua) (e atualizações de lá não aparecem automaticamente aqui).

## Licença e atribuições

- **Código-fonte:** licença **MIT**, baseado em [`chuma-beep/mathua`](https://github.com/chuma-beep/mathua).
- **Textos didáticos e diagramas:** herdam as licenças abertas dos materiais de origem traduzidos para o português — **CC BY-NC-SA 4.0** (OpenStax), **CC BY-NC 4.0** (Algebrica) e **CC BY 4.0** (ORCCA, [`https://pcc.edu/orcca`](https://pcc.edu/orcca)).

Consulte [`LICENSE`](LICENSE) e [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) para os detalhes completos.

---

## Procurando apenas conteúdo de Ensino Fundamental, Ensino Médio ou ENEM?

Use o **[Mathua Brasil Básica](https://github.com/mathua-ptbr/mathua-brasil-basica)**, uma edição mais leve e focada exclusivamente na educação básica e no ENEM.
