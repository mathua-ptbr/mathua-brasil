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

## 12. Trigonometria (`trig.*`)

- **Razões e funções (pt-BR vs. KaTeX):** `sine` → `seno`, `cosine` → `cosseno`, `tangent` → `tangente`, `cotangent` → `cotangente`, `secant` → `secante`, `cosecant` → `cossecante`. Na prosa use os nomes em português (`seno`, `cosseno`, `tangente`, `arco-seno`, `arco-cosseno`, `arco-tangente`, `arco-cotangente`); **mantenha os comandos KaTeX originais** (`\sin`, `\cos`, `\tan`, `\cot`, `\sec`, `\csc`, `\arcsin`, `\arccos`, `\arctan`) para preservar compatibilidade de renderização.
- **Recíprocas vs. inversas:** `reciprocal trig functions` → `funções trigonométricas recíprocas` (`\csc`, `\sec`, `\cot`); `inverse trig functions` → `funções trigonométricas inversas` (`arco-seno`, `arco-cosseno`, `arco-tangente`, `arco-cotangente`). Nunca chame `\csc`/`\sec`/`\cot` de "inversas".
- **Triângulo retângulo e ciclo trigonométrico:** `right triangle trigonometry` → `trigonometria no triângulo retângulo`; `opposite side` → `cateto oposto`; `adjacent side` → `cateto adjacente`; `hypotenuse` → `hipotenusa`; `unit circle` → `círculo trigonométrico` (ou `ciclo trigonométrico`); `reference angle` → `ângulo de referência`; `coterminal angles` → `arcos côngruos` (ou `ângulos côngruos`); `quadrant` → `quadrante`; `quadrantal angle` → `ângulo quadrantal`; `radian` → `radiano`; `degree` → `grau`; `gradian` → `grado`; `special angles` → `arcos notáveis` (ou `ângulos notáveis`); `arc length` → `comprimento de arco`; `circular sector` → `setor circular`; `circular segment` → `segmento circular`; `angle of elevation / depression` → `ângulo de elevação / depressão`; `bearing` → `rumo` (navegação); `clockwise / counterclockwise` → `sentido horário / sentido anti-horário`; `standard position` → `posição padrão`.
- **Identidades, equações e inequações:** `Pythagorean identity` → `identidade fundamental`; `cofunction identities` → `identidades de cofunções`; `even / odd identities` → `identidades pares e ímpares`; `sum and difference formulas` → `fórmulas de soma e diferença`; `double-angle formulas` → `fórmulas do arco duplo`; `triple-angle formulas` → `fórmulas do arco triplo`; `half-angle formulas` → `fórmulas do arco metade`; `power-reduction formulas` → `fórmulas de redução de potência`; `product-to-sum / sum-to-product` → `produto para soma / soma para produto`; `reduction formulas` → `fórmulas de redução (ao primeiro quadrante)`; `trigonometric equations / inequalities` → `equações / inequações trigonométricas`; `homogeneous` → `homogênea`; `extraneous solution` → `solução estranha`; `general solution` → `solução geral`.
- **Gráficos, ondas e movimento:** `sinusoidal` → `senoidal`; `amplitude` → `amplitude`; `period` → `período`; `frequency` → `frequência`; `phase shift` → `deslocamento de fase`; `vertical shift / midline` → `deslocamento vertical / linha média`; `simple harmonic motion` → `movimento harmônico simples`; `damped` → `amortecido`; `envelope` → `envoltória`; `beats` → `batimentos`; `phasor` → `fasor`; `angular / linear velocity` → `velocidade angular / linear`.
- **Triângulos quaisquer, vetores e polares:** `Law of Sines` → `Lei dos senos`; `Law of Cosines` → `Lei dos cossenos`; `Law of Tangents` → `Lei das tangentes`; `ambiguous case` → `caso ambíguo`; `polar coordinates` → `coordenadas polares`; `dot product` → `produto escalar`; `magnitude` → `módulo`; `scalar projection` → `projeção escalar`; `Chebyshev polynomials` → `polinômios de Chebyshev`; `half-angle tangent substitution` → `substituição da tangente do meio ângulo`.
- **Hiperbólicas e esféricas:** `hyperbolic sine / cosine / tangent / cotangent` → `seno / cosseno / tangente / cotangente hiperbólico(a)`; `catenary` → `catenária`; `Gudermannian` → `função / ângulo de Gudermann`; `spherical Law of Sines / Cosines` → `Lei dos senos / cossenos esférica`; `spherical excess` → `excesso esférico`; `haversine formula` → `fórmula de haversine`; `polar triangle` → `triângulo polar`.
- **Unidades:** usar sistema métrico em textos não acoplados a geradores Go; `pé`/`pés` em "pé da altura" ou "pé da perpendicular" é falso positivo de unidade imperial.

## 13. Pré-cálculo (`precalc.*`)

- **Geometria analítica e cônicas:** `distance formula` → `fórmula da distância`; `midpoint formula` → `fórmula do ponto médio`; `slope` → `coeficiente angular` / `inclinação`; `completing the square` → `completar quadrados`; `parabola / focus / directrix` → `parábola / foco / diretriz`; `ellipse / hyperbola` → `elipse / hipérbole`; `vertices / foci` → `vértices / focos`; `eccentricity` → `excentricidade`; `rotated conics` → `cônicas rotacionadas`; `standard / general form` → `forma padrão (reduzida) / forma geral`.
- **Funções, exponenciais e logaritmos:** `piecewise function` → `função definida por partes`; `floor / ceiling function` → `função piso / teto`; `Heaviside step function` → `função degrau de Heaviside`; `one-to-one` → `injetora`; `onto` → `sobrejetora`; `bijective` → `bijetora`; `average rate of change` → `taxa de variação média`; `composition / decomposition` → `composição / decomposição`; `transformations (shifts, reflections, stretches)` → `transformações (translações, reflexões, dilatações/contrações)`; `exponential growth / decay` → `crescimento / decaimento exponencial`; `compound interest` → `juros compostos`; `continuous compounding` → `capitalização contínua`; `doubling time` → `tempo de duplicação`; `half-life` → `meia-vida`; `logistic growth` → `crescimento logístico`; `Newton's law of cooling` → `lei do resfriamento de Newton`; `logarithmic scale` → `escala logarítmica`.
- **Polinômios, racionais e frações parciais:** `Remainder / Factor Theorem` → `Teorema do resto / do fator`; `Rational Root Theorem` → `Teorema das raízes racionais`; `multiplicity` → `multiplicidade`; `Descartes' rule of signs` → `regra de sinais de Descartes`; `conjugate root theorem` → `teorema da raiz conjugada`; `asymptote (vertical, horizontal, oblique/slant)` → `assíntota (vertical, horizontal, oblíqua)`; `removable discontinuity / hole` → `descontinuidade removível`; `sign chart` → `quadro de sinais`; `partial fraction decomposition` → `decomposição em frações parciais`; `repeated / irreducible quadratic factors` → `fatores repetidos / quadráticos irredutíveis`.
- **Sequências, séries, indução e combinatória:** `arithmetic / geometric sequence (common difference / ratio)` → `progressão aritmética — PA (razão) / progressão geométrica — PG (razão)`; `sigma / summation notation` → `notação de somatório`; `explicit / recursive formula` → `fórmula explícita / recorrente`; `closed form` → `forma fechada`; `telescoping sum` → `soma telescópica`; `monotonicity` → `monotonicidade`; `convergence` → `convergência`; `mathematical induction (base case, inductive hypothesis, inductive step)` → `indução matemática (caso base, hipótese indutiva, passo indutivo)`; `Binomial / Multinomial Theorem` → `Teorema binomial / multinomial`; `Pascal's triangle` → `triângulo de Pascal`.
- **Paramétricas, polares, trig e vetores:** `parametric equations` → `equações paramétricas`; `projectile motion` → `movimento de projéteis`; `cycloid` → `cicloide`; `polar coordinates` → `coordenadas polares`; `symmetry tests` → `testes de simetria`; `unit circle` → `círculo trigonométrico`; `harmonic motion` → `movimento harmônico`; `magnitude and direction` → `módulo e direção`; `dot product` → `produto escalar`; `unit vector` → `vetor unitário`; `resultant vector` → `vetor resultante`; `orthogonal components` → `componentes ortogonais`; `direction cosines` → `cossenos diretores`; `work` → `trabalho`.
- **Sistemas não lineares e unidades:** `nonlinear systems / inequalities` → `sistemas / inequações não lineares`; manter unidades no sistema métrico em textos não acoplados a geradores Go.

## 14. Números Complexos (`complex.*`)

- **Base e operações:** `imaginary unit` → `unidade imaginária`; `real / imaginary part` → `parte real / imaginária`; `complex conjugate` → `conjugado (de um número complexo)`; `modulus` → `módulo`; `argument` → `argumento`; `complex plane` → `plano complexo` (ou `plano de Argand-Gauss` quando já citado); `locus` → `lugar geométrico`; `polar / exponential form` → `forma polar / exponencial`; `Euler's formula / identity` → `fórmula / identidade de Euler`; `De Moivre's theorem` → `Teorema de De Moivre`; `roots of unity / primitive roots` → `raízes da unidade / raízes primitivas`.
- **Análise complexa e integração:** `analytic / holomorphic` → `analítica / holomorfa`; `Cauchy-Riemann equations` → `equações de Cauchy-Riemann`; `branch / branch cut` → `ramo / corte de ramificação`; `contour integration` → `integração de contorno`; `Cauchy-Goursat theorem` → `Teorema de Cauchy-Goursat`; `Cauchy integral formula` → `fórmula integral de Cauchy`; `residue / Residue Theorem` → `resíduo / Teorema dos resíduos`; `simple / higher-order pole` → `polo simples / de ordem superior`; `winding number` → `número de enrolamento`; `Jordan's lemma` → `lema de Jordan`; `Laurent series` → `série de Laurent`; `power series / radius of convergence` → `série de potências / raio de convergência`.
- **Inteiros gaussianos, geometria e polinômios:** `Gaussian integers / primes` → `inteiros gaussianos / primos gaussianos`; `norm` → `norma`; `unit / associate` → `unidade / associado`; `two-squares theorem` → `teorema dos dois quadrados`; `Pythagorean triples` → `ternos pitagóricos`; `Eisenstein integers` → `inteiros de Eisenstein`; `square lattice` → `rede quadrada`; `spiral similarity` → `semelhança espiral`; `Ptolemy's / triangle inequality` → `desigualdade de Ptolomeu / desigualdade triangular`; `centroid` → `baricentro`; `Fundamental Theorem of Algebra` → `Teorema Fundamental da Álgebra`; `discriminant / resultant` → `discriminante / resultante`; `split polynomial` → `polinômio cindido`; `Chebyshev polynomials` → `polinômios de Chebyshev`.
- **Funções especiais e topologia:** `gamma / beta function` → `função gama / beta`; `half-integers` → `semi-inteiros`; `Riemann zeta / theta function` → `função zeta / teta`; `Bessel / Airy / hypergeometric / polygamma / error function` → `função de Bessel / de Airy / hipergeométrica / poligama / erro`; `polylogarithm` → `polilogaritmo`; `Riemann sphere` → `esfera de Riemann`; `stereographic projection` → `projeção estereográfica`; `open / closed set` → `conjunto aberto / fechado`; `domain` → `domínio`.

## 15. Álgebra Linear (`linalg.*`)

| Inglês | Português (pt-BR) |
| --- | --- |
| matrix / row / column / entry | matriz / linha / coluna / entrada |
| row reduction / Gaussian elimination | escalonamento / eliminação de Gauss |
| row echelon form / RREF | forma escalonada / forma escalonada reduzida por linhas |
| identity matrix / inverse / transpose | matriz identidade / inversa / transposta |
| determinant / trace / rank / nullity | determinante / traço / posto / nulidade |
| Rank-Nullity Theorem | teorema do posto e da nulidade |
| vector space / subspace | espaço vetorial / subespaço |
| span / linear independence | gerador (subespaço gerado) / independência linear |
| basis / dimension / change of basis | base / dimensão / mudança de base |
| linear transformation / kernel / image | transformação linear / núcleo / imagem |
| eigenvalue / eigenvector / eigenspace | autovalor / autovetor / autoespaço |
| diagonalization / similar matrices | diagonalização / matrizes semelhantes |
| minimal polynomial / Cayley-Hamilton | polinômio minimal / Cayley-Hamilton |
| dot product / inner product / cross product | produto escalar / produto interno / produto vetorial |
| orthogonal / orthonormal / projection | ortogonal / ortonormal / projeção |
| orthogonal complement / least squares | complemento ortogonal / mínimos quadrados |
| singular value decomposition (SVD) | decomposição em valores singulares (SVD) |
| quadratic form / Sylvester's law | forma quadrática / lei de inércia de Sylvester |
| dual space / annihilator / quotient space | espaço dual / anulador / espaço quociente |
| adjoint / invariant subspace / direct sum | adjunta / subespaço invariante / soma direta |
| tensor product / exterior square / wedge product | produto tensorial / quadrado exterior / produto wedge |
| condition number / pivoting | número de condição / pivoteamento |
| forward error / backward error / machine epsilon | erro direto / erro reverso / épsilon de máquina |

## 16. Matemática Discreta (`discrete.*`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| permutation / combination / arrangement | permutação / combinação / arranjo |
| factorial / binomial coefficient / Pascal's triangle | fatorial / coeficiente binomial / triângulo de Pascal |
| pigeonhole principle / stars and bars / inclusion-exclusion | princípio da casa dos pombos / estrelas e barras / princípio da inclusão-exclusão |
| set / subset / power set / Cartesian product | conjunto / subconjunto / conjunto das partes / produto cartesiano |
| union / intersection / complement / symmetric difference | união / interseção / complemento / diferença simétrica |
| relation / equivalence relation / partial order / poset | relação / relação de equivalência / ordem parcial / conjunto parcialmente ordenado |
| countable / uncountable / Cantor's diagonal argument | enumerável / não enumerável / argumento diagonal de Cantor |
| proposition / truth value / truth table / tautology / contradiction | proposição / valor-verdade / tabela-verdade / tautologia / contradição |
| logical connective / implication / biconditional / converse / contrapositive | conectivo lógico / implicação / bicondicional / recíproca / contrapositiva |
| quantifier (universal / existential) / nested quantifiers | quantificador (universal / existencial) / quantificadores aninhados |
| conjunctive / disjunctive normal form (CNF / DNF) | forma normal conjuntiva / disjuntiva (FNC / FND) |
| mathematical induction / strong induction / well-ordering / structural induction | indução matemática / indução forte / boa ordenação / indução estrutural |
| proof by contradiction / counterexample / loop invariant | prova por contradição / contraexemplo / invariante de laço |
| graph / vertex (vertices) / edge / degree / adjacency | grafo / vértice (vértices) / aresta / grau / adjacência |
| path / cycle / connected / tree / spanning tree | caminho / ciclo / conexo / árvore / árvore geradora |
| Eulerian trail / Hamiltonian cycle / bipartite / matching | trilha euleriana / ciclo hamiltoniano / bipartido / emparelhamento |
| planar graph / graph coloring / chromatic number | grafo planar / coloração de grafos / número cromático |
| recurrence relation / generating function / master theorem | relação de recorrência / função geradora / teorema mestre |
| continued fraction / Zeckendorf representation | fração continuada / representação de Zeckendorf |
| finite state machine (DFA / NFA) / regular expression | máquina de estados finitos (AFD / AFN) / expressão regular |
| pumping lemma / context-free grammar / pushdown automaton / Turing machine | lema do bombeamento / gramática livre de contexto / autômato de pilha / máquina de Turing |
| decidable / undecidable / halting problem | decidível / indecidível / problema da parada |
| polynomial-time reduction / satisfiability (SAT) / NP-complete | redução em tempo polinomial / satisfatibilidade (SAT) / NP-completo |
| greedy algorithm / dynamic programming / divide and conquer / backtracking | algoritmo guloso / programação dinâmica / divisão e conquista / backtracking |
| binary search / quicksort / mergesort / Dijkstra's algorithm | busca binária / quicksort / mergesort / algoritmo de Dijkstra |
| Hamming code / linear code / parity-check matrix / Shannon entropy | código de Hamming / código linear / matriz de verificação de paridade / entropia de Shannon |
## 17. Estatística (`stat.*`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| sample space / outcome / event / complement | espaço amostral / resultado / evento / complemento |
| mutually exclusive / independent events | eventos mutuamente exclusivos / eventos independentes |
| conditional probability / Bayes' theorem / total probability | probabilidade condicional / teorema de Bayes / probabilidade total |
| odds / tree diagram / fundamental counting principle | chances / diagrama de árvore / princípio fundamental da contagem |
| arrangement (ordered) / combination (selection) | arranjo / combinação |
| random variable (discrete / continuous) / expected value | variável aleatória (discreta / contínua) / valor esperado (esperança) |
| variance / standard deviation / covariance / MAD | variância / desvio padrão / covariância / desvio médio absoluto |
| mean / median / mode / range / weighted mean / trimmed mean / midrange | média / mediana / moda / amplitude / média ponderada / média aparada / ponto médio do intervalo |
| geometric mean / harmonic mean / root mean square (RMS) | média geométrica / média harmônica / raiz da média dos quadrados (RMS) |
| quartile / percentile / interquartile range (IQR) / five-number summary | quartil / percentil / intervalo interquartil (IIQ) / resumo de cinco números |
| bar graph / line plot (dot plot) / histogram / box plot / stem-and-leaf plot | gráfico de barras / gráfico de pontos / histograma / box plot / diagrama de ramo e folha |
| two-way table / cumulative frequency table | tabela de dupla entrada / tabela de frequência acumulada |
| outlier / skewness / empirical rule / z-score | valor atípico (outlier) / assimetria / regra empírica / escore z |
| Bernoulli / binomial / geometric / hypergeometric / Poisson distribution | distribuição de Bernoulli / binomial / geométrica / hipergeométrica / de Poisson |
| uniform / normal (Gaussian) / standard normal / exponential / gamma / beta | distribuição uniforme / normal (gaussiana) / normal padrão / exponencial / gama / beta |
| Weibull / Cauchy / Pareto / chi-square / Student's t / lognormal / triangular | distribuição de Weibull / de Cauchy / de Pareto / qui-quadrado / t de Student / lognormal / triangular |
| negative binomial / multinomial distribution | distribuição binomial negativa / distribuição multinomial |
| sampling distribution / standard error / margin of error / confidence interval | distribuição amostral / erro padrão / margem de erro / intervalo de confiança |
| null hypothesis / alternative hypothesis / p-value / significance level | hipótese nula / hipótese alternativa / valor-p / nível de significância |
| Type I and Type II errors / statistical power / effect size | erros de tipo I e II / poder estatístico / tamanho de efeito |
| z-test / t-test (one-sample / two-sample / paired) / ANOVA | teste z / teste t (uma amostra / duas amostras / pareado) / ANOVA |
| chi-square goodness-of-fit / independence test / Fisher's exact / McNemar | teste de aderência qui-quadrado / teste de independência qui-quadrado / teste exato de Fisher / teste de McNemar |
| Kruskal-Wallis / Wilcoxon / Mann-Whitney / sign test / permutation test | teste de Kruskal-Wallis / teste de postos sinalizados de Wilcoxon / teste U de Mann-Whitney / teste dos sinais / teste de permutação |
| bootstrap / credible interval / Kaplan-Meier / missing data & imputation | bootstrap / intervalo de credibilidade / estimador de Kaplan-Meier / dados ausentes e imputação |
| least-squares regression / residual / correlation coefficient / R^2 | regressão por mínimos quadrados / resíduo / coeficiente de correlação / coeficiente de determinação (R²) |
| multiple / polynomial / logistic / Poisson / quantile / ridge regression | regressão múltipla / polinomial / logística / de Poisson / quantílica / ridge |
| prediction interval / Cook's distance / information criteria | intervalo de previsão / distância de Cook / critérios de informação |
| study design / sampling methods / levels of measurement / false discovery rate | delineamento de estudo / métodos de amostragem / níveis de mensuração / taxa de falsas descobertas |

## 18. Probabilidade (`prob.*`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| sigma-algebra / event / probability axioms / inclusion-exclusion | sigma-álgebra / evento / axiomas de probabilidade / inclusão-exclusão |
| conditional probability / multiplication rule / law of total probability | probabilidade condicional / regra da multiplicação / lei da probabilidade total |
| Bayes' theorem / conjugate prior / posterior predictive distribution | teorema de Bayes / distribuição a priori conjugada / distribuição preditiva a posteriori |
| pairwise and mutual independence | independência dois a dois e mútua |
| random variable / random vector / convolution | variável aleatória / vetor aleatório / convolução |
| probability mass function (PMF) / probability density function (PDF) | função de probabilidade / função densidade de probabilidade (FDP) |
| distribution function (CDF) / joint / marginal / conditional density | função de distribuição (FDA) / densidade conjunta / marginal / condicional |
| expectation / conditional expectation / law of total expectation / variance | esperança / esperança condicional / lei da esperança total / lei da variância total |
| moment generating function (MGF) / probability generating function (PGF) | função geradora de momentos (FGM) / função geradora de probabilidades (FGP) |
| characteristic function / continuity theorem / skewness and kurtosis | função característica / teorema da continuidade / assimetria e curtose |
| covariance / correlation / covariance matrix | covariância / correlação / matriz de covariância |
| order statistics / probability integral transform / memoryless property | estatísticas de ordem / transformação integral de probabilidade / propriedade sem memória |
| exponential family / Poisson process / binomial / geometric / Poisson / normal | família exponencial / processo de Poisson / distribuição binomial / geométrica / de Poisson / normal |
| weak law / strong law of large numbers / central limit theorem (CLT) / local CLT | lei fraca / lei forte dos grandes números / teorema central do limite (TCL) / TCL local |
| convergence almost surely / in probability / in distribution | convergência quase certa / em probabilidade / em distribuição |
| Borel-Cantelli lemmas / Slutsky's theorem / delta method / Berry-Esseen / Lindeberg | lemas de Borel-Cantelli / teorema de Slutsky / método delta / teorema de Berry-Esseen / condição de Lindeberg |
| Markov / Chebyshev / Chernoff / Hoeffding / Bernstein / McDiarmid inequality | desigualdade de Markov / de Chebyshev / limites de Chernoff / de Hoeffding / de Bernstein / de McDiarmid |
| Markov chain / transition matrix / stationary distribution / recurrence | cadeia de Markov / matriz de transição / distribuição estacionária / recorrência e tempos de retorno |
| random walk / branching process / renewal theory / queueing process / Brownian motion | caminhada aleatória / processo de ramificação / teoria da renovação / processo de filas / movimento browniano |
| martingale / optional stopping / martingale representation | martingal / parada opcional / representação de martingais |
| quadratic variation / Itô integral / Itô's formula / Itô isometry / SDE | variação quadrática / integral de Itô / fórmula de Itô / isometria de Itô / equação diferencial estocástica (EDE) |
| Girsanov's theorem / Fokker-Planck equation / Lévy's characterisation | teorema de Girsanov / equação de Fokker-Planck / caracterização de Lévy |
| Gaussian process / hidden Markov model / Kalman filter | processo gaussiano / modelo oculto de Markov / filtro de Kalman |
| Bayes risk / minimax decision rules / entropy / relative entropy / mutual information | risco de Bayes / regras de decisão minimax / entropia / entropia relativa / informação mútua |
| estimator / bias / consistency / sufficient statistic / Cramér-Rao bound / MLE | estimador / viés / consistência / estatística suficiente / limite de Cramér-Rao / máxima verossimilhança |
| multivariate normal / Dirichlet / Wishart / copula / elliptical distribution | normal multivariada / distribuição de Dirichlet / distribuição de Wishart / cópula / distribuição elíptica |
| coupon collector / birthday problem / occupancy / balls into bins / hashing collisions | colecionador de cupons / problema do aniversário / problemas de ocupação / bolas em caixas / colisões de hashing |
| hazard rate / survival function / reliability function / MTBF / series and parallel | taxa de falha / função de sobrevivência / função de confiabilidade / tempo médio entre falhas / sistemas em série e em paralelo |
