# Teorema da separação fonte-canal

O teorema da separação fonte-canal afirma que a transmissão confiável por um canal com ruído, sem distorção, pode ser realizada comprimindo-se a fonte e codificando-se o canal separadamente, e que o processamento conjunto não pode melhorar a taxa assintótica para uma única fonte e um único canal.

## Codificação separada de fonte e canal

Considere uma fonte discreta sem memória com taxa de entropia $H_s$ bits por símbolo da fonte e um canal discreto sem memória com capacidade $C$ bits por uso do canal. A codificação de fonte separada produz primeiro um fluxo de bits a uma taxa ligeiramente acima de $H_s$ bits por símbolo, e um código de canal então envia esses bits a uma taxa abaixo de $C$ bits por uso. A estratégia de separação é bem-sucedida sempre que $H_s<C$, com a probabilidade de erro de bloco tendendo a zero à medida que os comprimentos de bloco crescem. O código de fonte remove redundância e o código de canal adiciona redundância controlada para proteção.

## Casamento de taxas e o teorema da separação

O casamento de taxas exige que o número de usos do canal por símbolo da fonte satisfaça $n_c/n_s\ge H_s/C$. Reciprocamente, qualquer sistema confiável ponta a ponta que transmita uma fonte de taxa $H_s$ por um canal de capacidade $C$ deve satisfazer $H_s\le C$ no limite de blocos grandes, pois a desigualdade de Fano e a cadeia de processamento de dados limitam a informação da mensagem por $n_c C$, enquanto o bloco da fonte contém cerca de $n_s H_s$ bits de entropia. Quando a desigualdade vale estritamente, um código de fonte de taxa $R_s\in(H_s,C)$ e um código de canal de taxa $R_c\in(R_s,C)$ podem ser concatenados com distorção e erro tendendo a zero.

## Contagem de comprimento de bloco e ressalvas práticas

Para um comprimento de bloco da fonte $n_s$ e entropia $H_s$ bits por símbolo, o bloco carrega $n_s H_s$ bits. Na capacidade de canal $C$ bits por uso do canal, o número mínimo de usos é $\lceil n_s H_s/C\rceil$. Uma fonte que produz $S$ símbolos por segundo requer taxa de bits do canal de pelo menos $S H_s$ bits por segundo. O teorema é assintótico e pressupõe atraso e complexidade de código irrestritos. Em comprimento de bloco finito, a codificação conjunta fonte-canal pode explorar a redundância residual da fonte para melhorar o desempenho de erro ou distorção, e sob restrições de atraso ou complexidade a separação pode não ser ótima.

## Exemplo resolvido

Considere uma fonte com entropia $H_s=1,5$ bits por símbolo e um canal com capacidade $C=0,75$ bits por uso. O número mínimo de usos do canal por símbolo da fonte é
$$\frac{H_s}{C}=\frac{1,5}{0,75}=2.$$
Um bloco de 100 símbolos da fonte carrega $100\cdot 1,5=150$ bits e precisa de pelo menos $\lceil 150/0,75\rceil=200$ usos do canal. Se a fonte produz 1000 símbolos por segundo, a taxa de bits do canal necessária é $1000\cdot 1,5=1500$ bits por segundo. Esses números correspondem à desigualdade de casamento de taxas e mostram como a entropia da fonte, e não o tamanho bruto do alfabeto, determina a demanda do canal.

## Contraexemplo

A separação é uma afirmação assintótica sobre uma única fonte e um único canal sem memória. Para um bloco finito com restrição de atraso, ela nem sempre é ótima: enviar uma fonte correlacionada não comprimida diretamente por um canal com constelação densa pode superar a quantização e a codificação de canal separadas em comprimentos de bloco curtos. Além disso, para múltiplos usuários ou canais com informação lateral, a simples desigualdade escalar de separação deve ser substituída por uma região ou por uma afirmação de capacidade condicional. Esses fatos refutam a afirmação ampla demais de que o projeto separado é ótimo em todo cenário de comprimento finito.

### Erro comum

Um erro comum é usar $\log_2|\mathcal X|$ em vez da taxa de entropia da fonte $H_s$ ao calcular a taxa de canal necessária, o que superestima a exigência para fontes não uniformes. Outro erro é multiplicar a entropia da fonte pela capacidade do canal em vez de dividir para obter os usos do canal por símbolo da fonte. As unidades devem ser acompanhadas: a entropia é bits por símbolo, a capacidade é bits por uso e a razão entre elas é usos por símbolo.

## Conceitos relacionados

Esta aula baseia-se na codificação de fonte de Shannon e na recíproca da codificação de canal e conecta-se ao teorema de Shannon-Hartley e à capacidade do canal AWGN.
