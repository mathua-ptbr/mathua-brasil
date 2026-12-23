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

## 6. Decimais (`dec.*`)
| Inglês | Português (`pt-BR`) | Observação |
|---|---|---|
| terminating decimal | decimal exato | |
| repeating decimal | dízima periódica | |
| tenths / hundredths / thousandths | décimos / centésimos / milésimos | |
| decimal point | vírgula decimal | No `pt-BR` usar vírgula (`,`) em decimais |
| unit price | preço unitário | |
| change (money) | troco | |

## 7. Porcentagem (`pct.*`)
| Inglês | Português (`pt-BR`) | Observação |
|---|---|---|
| percent / percentage | porcentagem (ou por cento) | *por cento* após número (ex.: *20 por cento*) |
| benchmark percent | porcentagem de referência | ex.: 10%, 25%, 50% |
| percent increase / decrease | aumento / redução percentual | |
| percent change | variação percentual | |
| percent error | erro percentual | |
| percentage points | pontos percentuais | Não confundir com variação percentual |
| discount / sale price | desconto / preço promocional | |
| sales tax / tip | imposto / gorjeta | |
| commission | comissão | |
| markup / selling price | markup (acréscimo) / preço de venda | |
| simple interest | juros simples | *principal* = capital inicial |
| depreciation | depreciação | |
| reverse percent / original value | porcentagem inversa / valor original | |
| concentration | concentração | |

## 8. Razão e Proporção (`ratio.*`)
| Inglês | Português (`pt-BR`) | Observação |
|---|---|---|
| ratio | razão | |
| proportion | proporção | |
| rate / unit rate | taxa / taxa unitária | |
| ratio table | tabela de razão (ou tabela de proporção) | |
| proportional relationship | relação proporcional | |
| constant of proportionality | constante de proporcionalidade | |
| scale drawing / scale factor | desenho em escala / fator de escala (ou escala) | |
| similar figures | figuras semelhantes | |
| tape diagram | diagrama de barras | |
| part-to-whole ratio | razão parte-todo | |
| better buy | melhor compra | |
| density / speed | densidade / velocidade | |

## 9. Pré-Álgebra (`prealg.*`)
| Inglês | Português (`pt-BR`) | Observação |
|---|---|---|
| variable / constant term | variável / termo constante | |
| independent / dependent variable | variável independente / dependente | |
| algebraic expression | expressão algébrica | |
| evaluate an expression | calcular o valor da expressão | Evitar calque *"avaliar"* |
| like terms / combine like terms | termos semelhantes / reduzir termos semelhantes | |
| coefficient | coeficiente | |
| distributive property | propriedade distributiva | |
| factor out (common factor) | colocar um fator comum em evidência | |
| equation / literal equation | equação / equação literal (fórmula) | |
| inequality / compound inequality | inequação / inequação composta | |
| solution / no solution / infinitely many solutions | solução / sem solução (impossível) / infinitas soluções | |
| function table / function notation / function rule | tabela de função / notação de função / lei de formação (lei da função) | |
| rational / irrational / real numbers | números racionais / irracionais / reais | |
| dimensional analysis | análise dimensional | |
| significant figures / precision | algarismos significativos / precisão | |
| US customary units (`prealg.measure.*`) | unidades usuais (imperiais) | **Exceção à seção 2:** quando a aula *ensina* conversão de unidades usuais/imperiais (ex.: `prealg.measure.convert`, `capacity`, `weight`, `dimensional`, `temperature` °C↔°F), preservar as unidades ensinadas como conteúdo matemático |

## 10. Álgebra (`alg.*`)

| Inglês | Português (pt-BR) | Observação |
| --- | --- | --- |
| linear function (`y = mx + b`) | função afim | `função linear` para `y = mx` |
| linear equation | equação linear / equação do 1º grau | |
| slope | coeficiente angular / inclinação | `taxa de variação` em contexto |
| slope-intercept form (`y = mx + b`) | forma reduzida | |
| point-slope form | forma ponto-inclinação | |
| standard form (of a line) | forma geral (`Ax + By = C`) | |
| x-intercept / y-intercept | interseção com o eixo x / eixo y | também `raiz` (x) e `coeficiente linear` (y) |
| quadratic equation | equação do 2º grau / equação quadrática | |
| quadratic formula | fórmula de Bhaskara | manter `fórmula quadrática` se literal na forma padrão |
| completing the square | completar o quadrado / completamento de quadrados | |
| vertex form | forma canônica | |
| discriminant | discriminante (`Δ`) | |
| factoring / factor by grouping | fatoração / fatoração por agrupamento | `diferença de quadrados`, `soma/diferença de cubos` |
| synthetic division | método de Briot-Ruffini | |
| Vieta's formulas | relações de Girard | |
| end behavior | comportamento no infinito | |
| turning point | ponto de inflexão / ponto de extremo | alinhado ao conceito `alg.poly` |
| extraneous solution | solução estranha | |
| domain / codomain / range | domínio / contradomínio / imagem | nunca traduzir `range` de função como `intervalo` |
| one-to-one / onto / bijective | injetora / sobrejetora / bijetora | |
| piecewise function | função definida por partes | |
| floor / ceiling function | função piso / função teto | |
| absolute value | valor absoluto / módulo | `equação/inequação modular` |
| sign chart / sign analysis | análise de sinais / quadro de sinais | |
| rational expression / asymptote | expressão racional / assíntota | |
| rationalize the denominator | racionalizar o denominador | `conjugado` |
| arithmetic / geometric sequence | progressão aritmética (PA) / progressão geométrica (PG) | `razão` |
| sigma notation | notação sigma | |
| conic sections / parabola / ellipse / hyperbola | cônicas / parábola / elipse / hipérbole | `circunferência`, `foco`, `diretriz`, `vértice` |
| systems of equations (elimination / substitution) | sistemas de equações (adição ou eliminação / substituição) | `escalonamento` / `eliminação de Gauss` |

## 11. Geometria (`geo.*`)

| Inglês | Português (`pt-BR`) | Observação |
| --- | --- | --- |
| line / ray / line segment | reta / semirreta / segmento de reta | |
| plane / collinear / coplanar | plano / colinear / coplanar | |
| acute / right / obtuse / straight / reflex angle | ângulo agudo / reto / obtuso / raso / côncavo | |
| complementary / supplementary angles | ângulos complementares / suplementares | |
| vertical angles | ângulos opostos pelo vértice (OPV) | |
| transversal / corresponding / alternate interior angles | reta transversal / ângulos correspondentes / alternos internos | |
| consecutive (same-side) interior angles | ângulos colaterais internos | |
| perpendicular / angle bisector | mediatriz / bissetriz | `bissetriz` para ângulo; `mediatriz` para segmento |
| altitude / median (of a triangle) | altura / mediana | |
| triangle inequality | desigualdade triangular | |
| congruence criteria (SSS, SAS, ASA, AAS, HL) | critérios de congruência (LLL, LAL, ALA, LAA, cateto-hipotenusa) | |
| similarity / scale factor | semelhança / fator de escala (ou razão de semelhança) | |
| Pythagorean theorem / hypotenuse / leg | teorema de Pitágoras / hipotenusa / cateto | |
| quadrilateral / parallelogram / rhombus / trapezoid / kite | quadrilátero / paralelogramo / losango / trapézio / pipa (deltoide) | |
| polygon / diagonal / apothem / tessellation | polígono / diagonal / apótema / ladrilhamento (tesselações) | |
| circle / circumference / chord / secant / tangent | círculo (ou circunferência) / comprimento da circunferência / corda / secante / reta tangente | usar `circunferência` para a curva e `círculo` para a região quando houver distinção |
| central / inscribed angle | ângulo central / ângulo inscrito | |
| cyclic quadrilateral | quadrilátero cíclico (inscritível) | |
| arc / sector / segment (of a circle) | arco / setor circular / segmento circular | |
| coordinate plane / midpoint / section formula | plano cartesiano / ponto médio / fórmula da secção | |
| polar coordinates | coordenadas polares | |
| translation / reflection / rotation / dilation | translação / reflexão / rotação / dilatação (ou homotetia) | manter `homotetia` quando o conceito usar |
| isometry / symmetry | isometria / simetria | |
| prism / pyramid / cylinder / cone / sphere / frustum | prisma / pirâmide / cilindro / cone / esfera / tronco | |
| lateral / total surface area | área lateral / área total | |
| slant height | geratriz (cone) / apótema lateral (pirâmide) | |
| cross-section / net | seção transversal / planificação | |
