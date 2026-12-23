# Glossário e Convenções `pt-BR` — Mathua

## 1. Formatação e Tipografia
* **Separador decimal:** vírgula (`,`) em textos e decimais exibidos ao aluno (ex.: `0,75`, `2,5`).
* **Separador de milhar:** ponto (`.`) apenas em inteiros formatados (ex.: `1.200`).
* **Listas/tuplas em respostas:** ponto e vírgula (`;`) quando houver números decimais (ex.: `0,5; 1,25`).
* **Sem emojis:** proibido em código, testes e conteúdo (`test/noEmoji.test.ts`).
* **Placeholders:** preservar intactos `[[var]]`, `%s`, `%d`, `%v`, `$...$`, `$$...$$`.

## 2. Unidades de Medida (Política US -> Métrico)
* Converter unidades imperiais (polegadas, pés, jardas, milhas, libras, onças, galões, quartos, xícaras americanas, °F) para unidades métricas equivalentes (cm, m, km, g, kg, mL, L, °C) mantendo a aritmética da fração/resposta exata sempre que possível (ou adaptando o contexto mantendo os mesmos números).

## 3. Terminologia Matemática — Frações (`fractions`)
| English | Português (`pt-BR`) | Observações |
| --- | --- | --- |
| fraction | fração | |
| numerator / denominator | numerador / denominador | |
| proper / improper fraction | fração própria / imprópria | |
| mixed number | número misto | |
| unit fraction | fração unitária | $1/n$ |
| complex fraction | fração complexa | |
| equivalent fractions | frações equivalentes | |
| lowest terms / simplest form | forma irredutível | |
| simplify / reduce | simplificar / reduzir | Preferir *simplificar* ou *reduzir à forma irredutível* |
| greatest common factor (GCF) | máximo divisor comum (MDC) | |
| least common denominator (LCD) | menor denominador comum | |
| reciprocal | inverso (recíproco) | Usar *inverso*; explicar *(recíproco)* na introdução |
| benchmark fraction | fração de referência | |
| number line | reta numérica | |
| whole number (in fraction context) | número inteiro | *parte inteira* para `whole part` |
| word problem | problema | |
| carry / borrow / regroup | reagrupamento / empréstimo | *empréstimo* em `borrow` |
| repeating decimal | dízima periódica | |
| cross-multiplication | multiplicação cruzada | |
| area model | modelo de área | |
| measurement / partitive division | divisão por medida / divisão por partilha | |

## 4. Regras Descobertas no Piloto `fractions` (Track 3B)
* **Delimitadores KaTeX:** aulas em `teaching/` e geradores usam `\(...\)` e `\[...\]` além de `$...$` e `$$...$$`; o QA valida o balanceamento de todos os quatro.
* **Títulos `##` vs `kp/*.json`:** o campo `"section"` em `data/lessons/kp/<id>.json` precisa bater exatamente com o título `## ...` da aula correspondente (`TestRealDataKPSectionsResolve`).
* **Placeholders em `solutions/`:** `frac.{add.same,mixed.add,sub.same}.json` usam `[[op_ing]]` vindo de `opIng()` em `internal/generator/fractions/generators.go`. Ao traduzir `solutions/frac.*.json` na Fase 4, atualizar `opIng()` para `"somando"` / `"subtraindo"`.
* **Decimais em geradores Go:** manter `0.%02d`, `%.2f`, `%.3f`, `%g` em `Answer`, `Facts` e strings numéricas formatadas (o `internal/server/ptbr_display.go` converte `.` -> `,` e `{,}` em LaTeX na saída HTTP); em prosa fixa (ex.: `"0,5"`), já escrever com vírgula.
* **Múltipla escolha (`choices.go`):** preservar o formato `\n\nA) ...` emitido por `MultipleChoice(...)`.
## 5. Aritmética (`arith.*`)
| Inglês | Português (pt-BR) | Observação |
|---|---|---|
| place value | valor posicional | *unidades, dezenas, centenas, milhares, milhões* |
| expanded form | forma expandida | |
| rounding (nearest ten/hundred/thousand) | arredondar para a dezena/centena/milhar mais próxima | |
| addend / sum / difference | parcela / soma / diferença | |
| minuend / subtrahend | minuendo / subtraendo | |
| factor / multiple / product | fator (ou divisor) / múltiplo / produto | *divisor* ao falar de divisibilidade |
| dividend / divisor / quotient / remainder | dividendo / divisor / quociente / resto | |
| long division | divisão longa | |
| prime / composite number | número primo / número composto | |
| prime factorization | fatoração em primos | |
| least common multiple (LCM) | mínimo múltiplo comum (MMC) | |
| compatible numbers | números compatíveis | |
| fact family | família de fatos | |
| order of operations | ordem das operações | Manter *PEMDAS* quando mencionado; *colchetes* = brackets |
| base / exponent / power | base / expoente / potência | *quadrado perfeito*, *cubo perfeito* |
| square root / cube root | raiz quadrada / raiz cúbica | |
| absolute value | valor absoluto | |
| scientific notation | notação científica | |
| factorial | fatorial | |
| elapsed time | tempo decorrido | |
| unit price / unit rate | preço unitário / taxa unitária | |
| reasonable / estimate | razoável / estimar (estimativa) | |
| regroup / carry / borrow | reagrupamento / empréstimo | |
