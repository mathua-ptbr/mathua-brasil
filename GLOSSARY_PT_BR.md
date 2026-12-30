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
## 19. Cálculo (`calc.*` — `calculus`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| limit / one-sided limit / squeeze theorem | limite / limite lateral / teorema do confronto (sanduíche) |
| continuity / removable / jump discontinuity | continuidade / descontinuidade removível / de salto |
| Intermediate Value Theorem (IVT) / Extreme Value Theorem (EVT) | Teorema do Valor Intermediário (TVI) / Teorema de Weierstrass |
| derivative / tangent line / rate of change | derivada / reta tangente / taxa de variação |
| product / quotient / chain rule / implicit differentiation | regra do produto / do quociente / da cadeia / derivação implícita |
| related rates / linear approximation / differentials | taxas relacionadas / aproximação linear / diferenciais |
| critical point / inflection point / concavity | ponto crítico / ponto de inflexão / concavidade |
| Mean Value Theorem (MVT) / Rolle's theorem / L'Hôpital's rule | Teorema do Valor Médio (TVM) / Teorema de Rolle / regra de L'Hôpital |
| antiderivative / Riemann sum / definite / improper integral | primitiva (antiderivada) / soma de Riemann / integral definida / imprópria |
| Fundamental Theorem of Calculus (FTC) | Teorema Fundamental do Cálculo (TFC) |
| integration by parts / u-substitution / partial fractions | integração por partes / substituição simples / frações parciais |
| arc length / surface of revolution / washer / shell method | comprimento de arco / superfície de revolução / método dos anéis / cascas cilíndricas |
| sequence / series / radius / interval of convergence | sequência / série / raio / intervalo de convergência |
| ratio / root / integral / alternating series test | teste da razão / da raiz / da integral / das séries alternadas (Leibniz) |
| Taylor / Maclaurin series / remainder | série de Taylor / de Maclaurin / resto de Taylor |
| parametric curve / polar coordinates | curva paramétrica / coordenadas polares |
| partial derivative / gradient / directional derivative | derivada parcial / gradiente / derivada direcional |
| Jacobian / Hessian / Lagrange multipliers | jacobiano / hessiano / multiplicadores de Lagrange |
| multiple / line / surface integral / flux | integral múltipla / de linha / de superfície / fluxo |
| curl / divergence / Green's / Stokes' / Divergence theorem | rotacional / divergente / Teorema de Green / de Stokes / da Divergência (Gauss) |

## 20. Equações Diferenciais (`ode.*` — `odes`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| ordinary / partial differential equation (ODE / PDE) | equação diferencial ordinária / parcial (EDO / EDP) |
| initial value problem (IVP) / boundary value problem (BVP) | problema de valor inicial (PVI) / problema de contorno |
| separable / exact / homogeneous / linear equation | equação separável / exata / homogênea / linear |
| integrating factor / characteristic equation | fator integrante / equação característica |
| Wronskian / linear independence / fundamental set of solutions | wronskiano / independência linear / conjunto fundamental de soluções |
| undetermined coefficients / variation of parameters | coeficientes a determinar / variação dos parâmetros |
| Cauchy-Euler equation / reduction of order | equação de Cauchy-Euler / redução de ordem |
| Laplace transform / inverse Laplace / convolution / Heaviside step | transformada de Laplace / inversa de Laplace / convolução / função degrau de Heaviside |
| Dirac delta / impulse response / transfer function | delta de Dirac / resposta ao impulso / função de transferência |
| phase plane / equilibrium point / stability / saddle / node / spiral | plano de fase / ponto de equilíbrio / estabilidade / sela / nó / foco (espiral) |
| Fourier series / heat / wave / Laplace equation / separation of variables | série de Fourier / equação do calor / da onda / de Laplace / separação de variáveis |
| Sturm-Liouville problem / Bessel / Legendre functions | problema de Sturm-Liouville / funções de Bessel / de Legendre |

## 21. Análise Real (`ra.*` — `realanalysis`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| supremum / infimum / least upper bound | supremo / ínfimo / menor cota superior |
| Archimedean property / completeness axiom | propriedade arquimediana / axioma da completude |
| Cauchy sequence / subsequence / Bolzano-Weierstrass | sequência de Cauchy / subsequência / teorema de Bolzano-Weierstrass |
| limit superior / limit inferior (limsup / liminf) | limite superior / limite inferior |
| open / closed / compact / connected set / Heine-Borel | conjunto aberto / fechado / compacto / conexo / teorema de Heine-Borel |
| uniform continuity / Lipschitz continuous | continuidade uniforme / lipschitziana |
| pointwise / uniform convergence / Weierstrass M-test | convergência pontual / uniforme / teste M de Weierstrass |
| Riemann / Darboux / Lebesgue integrable | integrável à Riemann / à Darboux / à Lebesgue |
| metric space / complete metric space / contraction mapping | espaço métrico / espaço métrico completo / contração |
| Banach fixed-point theorem / Baire category | teorema do ponto fixo de Banach / categoria de Baire |
| Arzelà-Ascoli / Stone-Weierstrass theorem | teorema de Arzelà-Ascoli / de Stone-Weierstrass |
| measure / outer measure / measurable set / sigma-algebra | medida / medida exterior / conjunto mensurável / sigma-álgebra |
| Monotone / Dominated Convergence Theorem / Fatou's lemma | Teorema da Convergência Monótona / Dominada / lema de Fatou |

## 22. Álgebra Abstrata (`abstract.*` — `abstract`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| binary operation / identity / inverse / associative | operação binária / elemento neutro / inverso / associativa |
| group / abelian group / cyclic group / generator | grupo / grupo abeliano / grupo cíclico / gerador |
| subgroup / normal subgroup / coset / index | subgrupo / subgrupo normal / classe lateral / índice |
| Lagrange's theorem / Sylow theorems | teorema de Lagrange / teoremas de Sylow |
| symmetric / alternating / dihedral group | grupo simétrico / alternado / diedral |
| homomorphism / isomorphism / automorphism / kernel | homomorfismo / isomorfismo / automorfismo / núcleo |
| quotient group / First Isomorphism Theorem | grupo quociente / Primeiro Teorema do Isomorfismo |
| group action / orbit / stabilizer / Burnside's lemma | ação de grupo / órbita / estabilizador / lema de Burnside |
| ring / commutative ring / integral domain / field | anel / anel comutativo / domínio de integridade / corpo |
| ideal / prime / maximal / principal ideal (PID / UFD / ED) | ideal / ideal primo / maximal / principal (DIP / DFU / DE) |
| irreducible / Eisenstein's criterion / polynomial ring | irredutível / critério de Eisenstein / anel de polinômios |
| field extension / splitting field / algebraic closure / Galois group | extensão de corpos / corpo de decomposição / fecho algébrico / grupo de Galois |
| module / vector space over a field | módulo / espaço vetorial sobre um corpo |

## 23. Teoria dos Números (`nt.*` — `numtheory`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| divisibility / greatest common divisor (GCD) / Bézout's identity | divisibilidade / máximo divisor comum (MDC) / identidade de Bézout |
| Euclidean algorithm / linear Diophantine equation | algoritmo de Euclides / equação diofantina linear |
| congruence / residue class / modular arithmetic | congruência / classe residual / aritmética modular |
| Chinese Remainder Theorem (CRT) / Fermat's Little Theorem | Teorema Chinês dos Restos / Pequeno Teorema de Fermat |
| Euler's totient function / Wilson's theorem | função totiente de Euler / teorema de Wilson |
| primitive root / order modulo n / discrete logarithm | raiz primitiva / ordem módulo n / logaritmo discreto |
| quadratic residue / Legendre / Jacobi symbol / quadratic reciprocity | resíduo quadrático / símbolo de Legendre / de Jacobi / reciprocidade quadrática |
| arithmetic function / Möbius inversion / Dirichlet convolution | função aritmética / inversão de Möbius / convolução de Dirichlet |
| continued fraction / Pell's equation / Pythagorean triple | fração continuada / equação de Pell / terno pitagórico |
| Prime Number Theorem / Riemann zeta function / elliptic curve | Teorema dos Números Primos / função zeta de Riemann / curva elíptica |

## 24. Topologia (`topo.*` — `topology`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| topological space / open / closed set / basis / subbasis | espaço topológico / conjunto aberto / fechado / base / sub-base |
| interior / closure / boundary / limit point (accumulation) | interior / fecho / fronteira / ponto de acumulação |
| subspace / product / quotient topology | topologia induzida (de subespaço) / produto / quociente |
| continuous map / homeomorphism / topological invariant | aplicação contínua / homeomorfismo / invariante topológico |
| Hausdorff space / separation axioms (T1, T2, normal, regular) | espaço de Hausdorff / axiomas de separação (T1, T2, normal, regular) |
| compactness / sequential compactness / Tychonoff's theorem | compacidade / compacidade sequencial / teorema de Tychonoff |
| connectedness / path-connectedness / connected component | conexidade / conexidade por caminhos / componente conexa |
| homotopy / fundamental group / simply connected | homotopia / grupo fundamental / simplesmente conexo |
| covering space / deck transformation / van Kampen's theorem | espaço de recobrimento / transformação de recobrimento / teorema de Seifert-van Kampen |
| Euler characteristic / simplicial complex / homology / Brouwer fixed-point | característica de Euler / complexo simplicial / homologia / ponto fixo de Brouwer |

## 25. Teoria dos Grafos (`graph.*` — `graphtheory`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| undirected / directed graph (digraph) / multigraph / simple graph | grafo não direcionado / direcionado (dígrafo) / multigrafo / grafo simples |
| degree / in-degree / out-degree / handshake lemma | grau / grau de entrada / grau de saída / lema do aperto de mãos |
| walk / trail / path / cycle / girth / diameter | passeio / trilha / caminho / ciclo / cintura / diâmetro |
| connected component / strongly connected / bridge / articulation point | componente conexa / fortemente conexa / ponte / vértice de corte (articulação) |
| tree / forest / spanning tree / minimum spanning tree (MST) | árvore / floresta / árvore geradora / árvore geradora mínima (AGM) |
| bipartite / complete / regular / planar graph | grafo bipartido / completo / regular / planar |
| Kuratowski's theorem / Euler's formula / dual graph | teorema de Kuratowski / fórmula de Euler / grafo dual |
| matching / Hall's marriage theorem / vertex / edge cover | emparelhamento / teorema do casamento de Hall / cobertura por vértices / arestas |
| independent set / clique / chromatic number / chromatic polynomial | conjunto independente / clique / número cromático / polinômio cromático |
| network flow / max-flow min-cut theorem / Ford-Fulkerson | fluxo em redes / teorema do fluxo máximo-corte mínimo / Ford-Fulkerson |
| adjacency / incidence / Laplacian matrix / algebraic connectivity | matriz de adjacência / incidência / laplaciana / conectividade algébrica |

## 26. Análise Numérica (`numa.*` — `numerical`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| floating-point / rounding error / truncation error / machine epsilon | ponto flutuante / erro de arredondamento / erro de truncamento / épsilon de máquina |
| conditioning / stability / backward stability / condition number | condicionamento / estabilidade / estabilidade reversa / número de condição |
| bisection / Newton-Raphson / secant / fixed-point iteration | método da bissecção / Newton-Raphson / secante / iteração de ponto fixo |
| order of convergence / superlinear / quadratic convergence | ordem de convergência / convergência superlinear / quadrática |
| Lagrange / Newton / spline / Chebyshev interpolation | interpolação de Lagrange / de Newton / spline / de Chebyshev |
| LU / Cholesky / QR factorization / partial pivoting | decomposição LU / de Cholesky / QR / pivoteamento parcial |
| Jacobi / Gauss-Seidel / SOR / conjugate gradient | método de Jacobi / Gauss-Seidel / SOR / gradiente conjugado |
| power iteration / QR algorithm / eigenvalues | método das potências / algoritmo QR / autovalores |
| trapezoidal / Simpson's rule / Gaussian quadrature | regra do trapézio / de Simpson / quadratura gaussiana |
| Euler's method / Runge-Kutta (RK4) / stiff equation / CFL condition | método de Euler / Runge-Kutta (RK4) / equação rígida / condição CFL |

## 27. Otimização (`optim.*` — `optimization`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| objective function / decision variable / constraint / feasible region | função objetivo / variável de decisão / restrição / região viável |
| convex set / convex function / epigraph / Jensen's inequality | conjunto convexo / função convexa / epígrafo / desigualdade de Jensen |
| linear programming (LP) / simplex method / slack / surplus variable | programação linear (PL) / método simplex / variável de folga / de excesso |
| primal / dual problem / weak / strong duality / complementary slackness | problema primal / dual / dualidade fraca / forte / folga complementar |
| KKT conditions / Lagrange multiplier / Slater's condition | condições KKT / multiplicador de Lagrange / condição de Slater |
| gradient descent / stochastic gradient descent (SGD) / momentum | descida do gradiente / gradiente descendente estocástico (SGD) / momento |
| Newton's method / quasi-Newton / BFGS / line search / trust region | método de Newton / quase-Newton / BFGS / busca linear / região de confiança |
| proximal operator / ADMM / projected gradient / subgradient | operador proximal / ADMM / gradiente projetado / subgradiente |
| integer programming / branch and bound / cutting plane | programação inteira / branch and bound / plano de corte |

## 28. Aprendizado de Máquina (`ml.*` — `machinelearning`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| supervised / unsupervised / reinforcement learning | aprendizado supervisionado / não supervisionado / por reforço |
| training / validation / test set / cross-validation | conjunto de treino / validação / teste / validação cruzada |
| bias-variance tradeoff / overfitting / underfitting / regularization (L1, L2) | dilema viés-variância / sobreajuste (overfitting) / subajuste (underfitting) / regularização (L1, L2) |
| linear / logistic regression / ridge / lasso | regressão linear / logística / ridge / lasso |
| loss function / cross-entropy / mean squared error (MSE) | função de perda / entropia cruzada / erro quadrático médio (EQM) |
| gradient descent / backpropagation / learning rate / epoch / batch | descida do gradiente / retropropagação / taxa de aprendizado / época / lote (batch) |
| support vector machine (SVM) / kernel trick / margin | máquina de vetores de suporte (SVM) / truque do kernel / margem |
| decision tree / random forest / gradient boosting / Gini impurity | árvore de decisão / floresta aleatória / gradient boosting / impureza de Gini |
| k-means clustering / principal component analysis (PCA) / EM algorithm | agrupamento k-médias / análise de componentes principais (PCA) / algoritmo EM |
| precision / recall / F1 score / ROC curve / AUC / confusion matrix | precisão / revocação (recall) / escore F1 / curva ROC / AUC / matriz de confusão |
| neural network / activation function / softmax / attention / transformer | rede neural / função de ativação / softmax / atenção / transformer |

## 29. Estruturas de Dados e Algoritmos (`dsa.*` — `dsa`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| time / space complexity / Big-O / Big-Theta / Big-Omega | complexidade de tempo / espaço / notação Big-O / Big-Theta / Big-Omega |
| amortized analysis / recurrence / master theorem | análise amortizada / recorrência / teorema mestre |
| array / linked list / stack / queue / deque | vetor (array) / lista encadeada / pilha / fila / deque |
| hash table / collision / chaining / open addressing / load factor | tabela hash / colisão / encadeamento / endereçamento aberto / fator de carga |
| binary tree / binary search tree (BST) / AVL / red-black tree / B-tree | árvore binária / árvore binária de busca (ABB) / AVL / rubro-negra / árvore B |
| heap / binary heap / priority queue / heapify | heap / heap binário / fila de prioridades / heapify |
| trie / disjoint-set union (Union-Find) / path compression | trie / união e busca (Union-Find) / compressão de caminhos |
| breadth-first search (BFS) / depth-first search (DFS) / topological sort | busca em largura (BFS) / busca em profundidade (DFS) / ordenação topológica |
| Dijkstra / Bellman-Ford / Floyd-Warshall / Kruskal / Prim | algoritmo de Dijkstra / Bellman-Ford / Floyd-Warshall / Kruskal / Prim |
| quicksort / mergesort / heapsort / counting sort / radix sort / stable sort | quicksort / mergesort / heapsort / counting sort / radix sort / ordenação estável |
| dynamic programming / memoization / greedy / divide and conquer | programação dinâmica / memoização / algoritmo guloso / divisão e conquista |
| segment tree / Fenwick tree (BIT) / string matching (KMP) | árvore de segmentos / árvore de Fenwick (BIT) / casamento de cadeias (KMP) |

## 30. Lógica Matemática (`logic.*` — `logic`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| propositional / first-order (predicate) logic | lógica proposicional / de primeira ordem (de predicados) |
| syntax / semantics / structure / interpretation / model | sintaxe / semântica / estrutura / interpretação / modelo |
| satisfiable / valid / tautology / semantic entailment | satisfatível / válido / tautologia / consequência semântica |
| deduction / natural deduction / sequent calculus / resolution | dedução / dedução natural / cálculo de sequentes / resolução |
| soundness / completeness / compactness theorem / Löwenheim-Skolem | correção / completude / teorema da compacidade / Löwenheim-Skolem |
| Peano arithmetic / Gödel's incompleteness theorems / Gödel numbering | aritmética de Peano / teoremas da incompletude de Gödel / numeração de Gödel |
| recursive / decidable / recursively enumerable / Turing degree | recursivo / decidível / recursivamente enumerável / grau de Turing |
| ZFC / axiom of choice / ordinal / cardinal / continuum hypothesis | ZFC / axioma da escolha / ordinal / cardinal / hipótese do contínuo |

## 31. Teoria das Categorias (`cat.*` — `categorytheory`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| category / object / morphism / identity / composition | categoria / objeto / morfismo / identidade / composição |
| monomorphism / epimorphism / isomorphism / endomorphism | monomorfismo / epimorfismo / isomorfismo / endomorfismo |
| initial / terminal / zero object / product / coproduct | objeto inicial / terminal / nulo / produto / coproduto |
| equalizer / coequalizer / pullback / pushout / limit / colimit | igualador / coigualador / pullback / pushout / limite / colimite |
| functor / contravariant / covariant / faithful / full / essentially surjective | funtor / contravariante / covariante / fiel / pleno / essencialmente sobrejetor |
| natural transformation / natural isomorphism / Yoneda lemma | transformação natural / isomorfismo natural / lema de Yoneda |
| adjunction / left / right adjoint / unit / counit | adjunção / adjunto à esquerda / à direita / unidade / counidade |
| monad / comonad / Kleisli category / abelian category / exact sequence | mônada / comônada / categoria de Kleisli / categoria abeliana / sequência exata |

## 32. Geometria Algébrica (`ag.*` — `algebraicgeometry`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| affine / projective space / variety / algebraic set | espaço afim / projetivo / variedade / conjunto algébrico |
| Zariski topology / coordinate ring / Hilbert's Nullstellensatz | topologia de Zariski / anel de coordenadas / Nullstellensatz de Hilbert |
| irreducible / dimension / Krull dimension / Noetherian ring | irredutível / dimensão / dimensão de Krull / anel noetheriano |
| rational map / birational equivalence / blow-up / resolution of singularities | aplicação racional / equivalência birracional / explosão (blow-up) / resolução de singularidades |
| singular point / smooth / nonsingular / tangent space | ponto singular / liso (não singular) / espaço tangente |
| sheaf / presheaf / stalk / ringed space / scheme / Spec | feixe / pré-feixe / talo / espaço anelado / esquema / Spec |
| divisor / Picard group / Riemann-Roch theorem / Bézout's theorem | divisor / grupo de Picard / teorema de Riemann-Roch / teorema de Bézout |
| elliptic curve / genus / intersection multiplicity | curva elíptica / gênero / multiplicidade de interseção |

## 33. Análise Funcional (`fa.*` — `functionalanalysis`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| normed space / Banach space / Hilbert space / inner product | espaço normado / espaço de Banach / espaço de Hilbert / produto interno |
| bounded linear operator / operator norm / dual space | operador linear limitado / norma de operador / espaço dual |
| Hahn-Banach / Uniform Boundedness / Open Mapping / Closed Graph | teorema de Hahn-Banach / da Limitação Uniforme / da Aplicação Aberta / do Gráfico Fechado |
| reflexive space / weak / weak-* convergence | espaço reflexivo / convergência fraca / fraca-* |
| orthonormal basis / Parseval's identity / Riesz representation | base ortonormal / identidade de Parseval / teorema da representação de Riesz |
| compact operator / Fredholm alternative / adjoint / self-adjoint | operador compacto / alternativa de Fredholm / adjunto / autoadjunto |
| spectrum / point / continuous / residual spectrum / resolvent | espectro / espectro pontual / contínuo / residual / resolvente |
| spectral theorem / distribution / Sobolev space | teorema espectral / distribuição / espaço de Sobolev |

## 34. Geometria Diferencial (`diffgeo.*` — `differentialgeometry`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| smooth manifold / chart / atlas / tangent / cotangent bundle | variedade diferenciável / carta / atlas / fibrado tangente / cotangente |
| vector field / Lie bracket / differential form / exterior derivative | campo vetorial / colchete de Lie / forma diferencial / derivada exterior |
| pullback / pushforward / Stokes' theorem on manifolds / de Rham cohomology | pullback / pushforward / teorema de Stokes em variedades / cohomologia de de Rham |
| curvature / torsion / Frenet-Serret frame / Gaussian / mean curvature | curvatura / torção / triedro de Frenet-Serret / curvatura gaussiana / média |
| first / second fundamental form / Gauss-Bonnet theorem | primeira / segunda forma fundamental / teorema de Gauss-Bonnet |
| Riemannian metric / Levi-Civita connection / covariant derivative | métrica riemanniana / conexão de Levi-Civita / derivada covariante |
| geodesic / parallel transport / exponential map / Riemann curvature tensor | geodésica / transporte paralelo / aplicação exponencial / tensor de curvatura de Riemann |
| vector bundle / connection / curvature / Chern class | fibrado vetorial / conexão / curvatura / classe de Chern |

## 35. Mecânica Clássica (`mech.*` — `classicalmechanics`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| kinematics / velocity / acceleration / projectile / circular motion | cinemática / velocidade / aceleração / lançamento oblíquo / movimento circular |
| Newton's laws / net force / friction / normal / tension | leis de Newton / força resultante / atrito / normal / tração |
| work / kinetic / potential energy / conservation of energy | trabalho / energia cinética / potencial / conservação de energia |
| linear / angular momentum / torque / moment of inertia / impulse | momento linear / angular / torque / momento de inércia / impulso |
| rigid body / center of mass / rolling without slipping | corpo rígido / centro de massa / rolamento sem deslizamento |
| simple harmonic oscillator / damping / resonance / coupled oscillators | oscilador harmônico simples / amortecimento / ressonância / osciladores acoplados |
| central force / Kepler's laws / reduced mass / effective potential | força central / leis de Kepler / massa reduzida / potencial efetivo |
| generalized coordinates / Lagrangian / Euler-Lagrange equations / action | coordenadas generalizadas / lagrangiana / equações de Euler-Lagrange / ação |
| Hamiltonian / canonical equations / Poisson bracket / Noether's theorem | hamiltoniana / equações canônicas / colchete de Poisson / teorema de Noether |

## 36. Eletromagnetismo (`em.*` — `electromagnetism`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| electric charge / Coulomb's law / electric field / flux / Gauss's law | carga elétrica / lei de Coulomb / campo elétrico / fluxo / lei de Gauss |
| electric potential / equipotential / capacitance / dielectric | potencial elétrico / equipotencial / capacitância / dielétrico |
| current / current density / resistance / Ohm's law / Kirchhoff's rules | corrente / densidade de corrente / resistência / lei de Ohm / leis de Kirchhoff |
| magnetic field / Lorentz force / Biot-Savart / Ampère's law | campo magnético / força de Lorentz / lei de Biot-Savart / lei de Ampère |
| electromagnetic induction / Faraday's law / Lenz's law / inductance | indução eletromagnética / lei de Faraday / lei de Lenz / indutância |
| displacement current / Maxwell's equations / Poynting vector | corrente de deslocamento / equações de Maxwell / vetor de Poynting |
| electromagnetic wave / wave equation / polarization / skin depth | onda eletromagnética / equação de onda / polarização / profundidade pelicular |
| boundary conditions / method of images / multipole expansion | condições de contorno / método das imagens / expansão multipolar |

## 37. Termodinâmica e Mecânica Estatística (`thermo.*` — `thermostatmech`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| temperature / ideal gas law / equation of state / thermal equilibrium | temperatura / lei dos gases ideais / equação de estado / equilíbrio térmico |
| heat / work / internal energy / enthalpy / heat capacity | calor / trabalho / energia interna / entalpia / capacidade térmica |
| First / Second / Third Law of Thermodynamics / Carnot cycle / efficiency | Primeira / Segunda / Terceira Lei da Termodinâmica / ciclo de Carnot / rendimento |
| entropy / reversible / irreversible process / Clausius inequality | entropia / processo reversível / irreversível / desigualdade de Clausius |
| Helmholtz / Gibbs free energy / chemical potential / Maxwell relations | energia livre de Helmholtz / de Gibbs / potencial químico / relações de Maxwell |
| phase transition / Clausius-Clapeyron / critical point | transição de fase / equação de Clausius-Clapeyron / ponto crítico |
| microstate / macrostate / multiplicity / Boltzmann entropy | microestado / macroestado / multiplicidade / entropia de Boltzmann |
| microcanonical / canonical / grand canonical ensemble / partition function | ensemble microcanônico / canônico / grande canônico / função de partição |
| equipartition theorem / Maxwell-Boltzmann / Fermi-Dirac / Bose-Einstein | teorema da equipartição / distribuição de Maxwell-Boltzmann / Fermi-Dirac / Bose-Einstein |

## 38. Ondas, Óptica e Mecânica Quântica (`qm.*` — `quantummechanics`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| wave equation / wavelength / frequency / phase / group velocity | equação de onda / comprimento de onda / frequência / velocidade de fase / de grupo |
| standing wave / normal mode / interference / diffraction / Snell's law | onda estacionária / modo normal / interferência / difração / lei de Snell |
| wave-particle duality / de Broglie wavelength / photoelectric effect | dualidade onda-partícula / comprimento de onda de de Broglie / efeito fotoelétrico |
| wave function / Born rule / probability density / normalization | função de onda / regra de Born / densidade de probabilidade / normalização |
| Schrödinger equation (time-dependent / independent) / stationary state | equação de Schrödinger (dependente / independente do tempo) / estado estacionário |
| particle in a box / potential well / harmonic oscillator / tunneling | partícula na caixa / poço de potencial / oscilador harmônico / tunelamento |
| Hermitian operator / observable / eigenvalue / commutator / uncertainty principle | operador hermitiano / observável / autovalor / comutador / princípio da incerteza |
| bra-ket notation / angular momentum / spin / Pauli matrices / perturbation theory | notação bra-ket / momento angular / spin / matrizes de Pauli / teoria de perturbação |

## 39. Teoria dos Jogos e Desenho de Mecanismos (`games.*` — `gametheory`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| player / strategy / pure / mixed strategy / payoff / utility | jogador / estratégia / estratégia pura / mista / pagamento (payoff) / utilidade |
| normal-form / extensive-form game / game tree / information set | jogo na forma normal (estratégica) / forma extensiva / árvore de jogo / conjunto de informação |
| dominant strategy / iterated elimination / best response | estratégia dominante / eliminação iterada / melhor resposta |
| Nash equilibrium / subgame perfect equilibrium / backward induction | equilíbrio de Nash / equilíbrio perfeito em subjogos / indução retroativa |
| zero-sum game / minimax theorem / Prisoner's Dilemma | jogo de soma zero / teorema minimax / Dilema dos Prisioneiros |
| Bayesian game / Bayesian Nash equilibrium / signaling game | jogo bayesiano / equilíbrio de Nash bayesiano / jogo de sinalização |
| cooperative game / Shapley value / core / bargaining | jogo cooperativo / valor de Shapley / núcleo (core) / barganha |
| mechanism design / incentive compatibility / revelation principle / VCG / auction | desenho de mecanismos / compatibilidade de incentivos / princípio da revelação / VCG / leilão |

## 40. Teoria da Informação (`info.*` — `informationtheory`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| Shannon entropy / joint / conditional entropy / mutual information | entropia de Shannon / entropia conjunta / condicional / informação mútua |
| relative entropy / Kullback-Leibler (KL) divergence | entropia relativa / divergência de Kullback-Leibler (KL) |
| Jensen's / data processing / Fano's inequality | desigualdade de Jensen / de processamento de dados / de Fano |
| asymptotic equipartition property (AEP) / typical set | propriedade de equipartição assintótica (AEP) / conjunto típico |
| source coding / Kraft inequality / Huffman coding / prefix-free code | codificação de fonte / desigualdade de Kraft / código de Huffman / código de prefixo |
| channel capacity / discrete memoryless channel (BSC, BEC) | capacidade de canal / canal discreto sem memória (BSC, BEC) |
| noisy-channel coding theorem / differential entropy / Gaussian channel | teorema da codificação de canal com ruído / entropia diferencial / canal gaussiano |
| error-correcting code / Hamming distance / parity-check / rate-distortion | código corretor de erros / distância de Hamming / verificação de paridade / taxa-distorção |

## 41. Mecânica do Contínuo e dos Fluidos (`fluids.*` — `continuumfluids`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| stress tensor / strain tensor / Cauchy's theorem / Hooke's law | tensor de tensões / tensor de deformações / teorema de Cauchy / lei de Hooke |
| Lagrangian / Eulerian description / material derivative | descrição lagrangiana / euleriana / derivada material |
| continuity equation / incompressibility / streamline / vorticity / circulation | equação da continuidade / incompressibilidade / linha de corrente / vorticidade / circulação |
| Bernoulli's equation / hydrostatics / Pascal's / Archimedes' principle | equação de Bernoulli / hidrostática / princípio de Pascal / de Arquimedes |
| Navier-Stokes equations / viscosity / Newtonian fluid | equações de Navier-Stokes / viscosidade / fluido newtoniano |
| Reynolds number / laminar / turbulent flow / boundary layer | número de Reynolds / escoamento laminar / turbulento / camada limite |
| Couette / Poiseuille flow / potential flow / velocity potential / stream function | escoamento de Couette / de Poiseuille / escoamento potencial / potencial de velocidades / função corrente |

## 42. Matemática Financeira (`finmath.*` — `financialmath`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| simple / compound interest / continuous compounding / discount factor | juros simples / compostos / capitalização contínua / fator de desconto |
| present / future value / annuity / perpetuity / net present value (NPV) | valor presente / futuro / anuidade / perpetuidade / valor presente líquido (VPL) |
| internal rate of return (IRR) / bond / yield to maturity / duration / convexity | taxa interna de retorno (TIR) / título / yield até o vencimento / duration / convexidade |
| arbitrage / no-arbitrage pricing / risk-neutral measure / replicating portfolio | arbitragem / precificação sem arbitragem / medida neutra ao risco / carteira replicante |
| binomial tree / Black-Scholes formula / Greeks (delta, gamma, vega, theta) | árvore binomial / fórmula de Black-Scholes / gregas (delta, gamma, vega, theta) |
| European / American option / call / put / put-call parity | opção europeia / americana / opção de compra (call) / de venda (put) / paridade put-call |
| Brownian motion / Itô's lemma / stochastic differential equation / geometric BM | movimento browniano / lema de Itô / equação diferencial estocástica / MB geométrico |
| Markowitz portfolio / Sharpe ratio / CAPM / VaR | carteira de Markowitz / índice de Sharpe / CAPM / Valor em Risco (VaR) |

## 43. Matemática Atuarial (`act.*` — `actuarialmath`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| survival function / force of mortality / hazard rate / life table | função de sobrevivência / força de mortalidade / taxa de risco / tábua de mortalidade |
| curtate / complete future lifetime / expectation of life | tempo de vida futuro discreto / contínuo / esperança de vida |
| life insurance / whole life / term / endowment insurance | seguro de vida / vida inteira / temporário / dotal |
| life annuity / commutation functions / equivalence principle | renda vitalícia / funções de comutação / princípio da equivalência |
| net / gross premium / benefit reserve / prospective / retrospective reserve | prêmio puro (líquido) / comercial (bruto) / reserva matemática / prospectiva / retrospectiva |
| loss distribution / deductible / policy limit / coinsurance | distribuição de sinistros / franquia / limite de cobertura / cosseguro |
| aggregate loss / collective risk model / ruin probability / Lundberg bound | perda agregada / modelo de risco coletivo / probabilidade de ruína / cota de Lundberg |
| credibility theory / Bühlmann credibility | teoria da credibilidade / credibilidade de Bühlmann |

## 44. Biologia Matemática (`bio.*` — `mathbiology`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| exponential / logistic growth / carrying capacity / Malthusian model | crescimento exponencial / logístico / capacidade de suporte / modelo malthusiano |
| Leslie matrix / age-structured population / Allee effect | matriz de Leslie / população estruturada por idade / efeito Allee |
| Lotka-Volterra / predator-prey / competition / mutualism | Lotka-Volterra / predador-presa / competição / mutualismo |
| compartmental model / SIR / SIS / SEIR / basic reproduction number (R0) | modelo compartimental / SIR / SIS / SEIR / número básico de reprodução (R0) |
| endemic / disease-free equilibrium / herd immunity threshold | equilíbrio endêmico / livre de doença / limiar de imunidade coletiva |
| Michaelis-Menten kinetics / Hill equation / enzyme kinetics | cinética de Michaelis-Menten / equação de Hill / cinética enzimática |
| reaction-diffusion / Turing instability / Fisher-KPP / pattern formation | reação-difusão / instabilidade de Turing / Fisher-KPP / formação de padrões |
| Hardy-Weinberg equilibrium / genetic drift / Wright-Fisher / evolutionary game (ESS) | equilíbrio de Hardy-Weinberg / deriva genética / Wright-Fisher / estratégia evolutivamente estável (EEE) |

## 45. Processamento de Sinais e Controle (`sigctrl.*` — `signalcontrol`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| continuous-time / discrete-time signal / sampling theorem / Nyquist / aliasing | sinal contínuo / discreto / teorema da amostragem / Nyquist / aliasing |
| LTI system / impulse response / convolution / BIBO stability | sistema LIT / resposta ao impulso / convolução / estabilidade BIBO |
| Fourier transform / DTFT / DFT / FFT / spectrum / bandwidth | transformada de Fourier / DTFT / DFT / FFT / espectro / largura de banda |
| Laplace / z-transform / region of convergence (ROC) / pole / zero | transformada de Laplace / transformada Z / região de convergência / polo / zero |
| FIR / IIR filter / low-pass / high-pass / band-pass / Butterworth | filtro FIR / IIR / passa-baixa / passa-alta / passa-faixa / Butterworth |
| feedback / open-loop / closed-loop / transfer function / PID controller | realimentação / malha aberta / malha fechada / função de transferência / controlador PID |
| Bode plot / Nyquist plot / root locus / gain / phase margin / Routh-Hurwitz | diagrama de Bode / de Nyquist / lugar das raízes / margem de ganho / de fase / Routh-Hurwitz |
| state-space / controllability / observability / LQR / Kalman filter | espaço de estados / controlabilidade / observabilidade / LQR / filtro de Kalman |

## 46. Pesquisa Operacional (`or.*` — `operationsresearch`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| linear / integer / mixed-integer programming (LP / IP / MILP) | programação linear / inteira / inteira mista (PL / PI / PLIM) |
| network flow / shortest path / minimum cost flow / transportation / assignment | fluxo em redes / caminho mínimo / fluxo de custo mínimo / transporte / designação |
| dynamic programming / Bellman equation / knapsack problem | programação dinâmica / equação de Bellman / problema da mochila |
| Markov chain / transition matrix / stationary / absorbing state | cadeia de Markov / matriz de transição / distribuição estacionária / estado absorvente |
| queueing theory / M/M/1 / M/M/c / Little's law / arrival / service rate | teoria das filas / M/M/1 / M/M/c / lei de Little / taxa de chegada / de atendimento |
| inventory model / EOQ / newsvendor / safety stock / reorder point | modelo de estoque / lote econômico (LEC/EOQ) / jornaleiro / estoque de segurança / ponto de pedido |
| PERT / CPM / critical path / slack time / Monte Carlo simulation | PERT / CPM / caminho crítico / folga / simulação de Monte Carlo |

## 47. Física Matemática (`mathphys.*` — `mathematicalphysics`)

| Inglês | Português (`pt-BR`) |
| --- | --- |
| curvilinear coordinates / scale factors / tensor / covariant / contravariant | coordenadas curvilíneas / fatores de escala / tensor / covariante / contravariante |
| Dirac delta / Green's function / Sturm-Liouville / eigenfunction expansion | delta de Dirac / função de Green / Sturm-Liouville / expansão em autofunções |
| Legendre / Hermite / Laguerre / Bessel / spherical harmonics | polinômios de Legendre / de Hermite / de Laguerre / funções de Bessel / harmônicos esféricos |
| calculus of variations / Euler-Lagrange / functional derivative / Noether | cálculo variacional / equação de Euler-Lagrange / derivada funcional / Noether |
| Lie group / Lie algebra / structure constants / representation | grupo de Lie / álgebra de Lie / constantes de estrutura / representação |
| asymptotic expansion / steepest descent / WKB approximation / perturbation | expansão assintótica / descida mais íngreme / aproximação WKB / perturbação |
| differential forms / Hodge star / instanton / Yang-Mills / Chern class | formas diferenciais / estrela de Hodge / instanton / Yang-Mills / classe de Chern |
