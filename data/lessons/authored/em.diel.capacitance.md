# Capacitância e associações de capacitores

Dois condutores isolados carregando cargas iguais e opostas $+Q$ e $-Q$ estabelecem uma diferença de potencial $\Delta V$ proporcional a $Q$. A razão entre elas $C = Q/\Delta V$ é a capacitância, uma propriedade puramente geométrica e de material que mede quanta carga o sistema armazena por volt aplicado. Os capacitores armazenam energia eletrostática no interior do campo elétrico entre suas placas, suavizam flutuações de tensão em fontes de alimentação e definem escalas de temporização em circuitos eletrônicos. Quando vários capacitores são ligados em associações, a conservação da carga e os nós equipotenciais permitem reduzir todo o conjunto a uma única capacitância equivalente.

## Capacitância de placas paralelas e carga armazenada

Para duas grandes placas condutoras paralelas de área $A$ separadas por uma distância $d \ll \sqrt{A}$ e preenchidas com um dielétrico linear uniforme de constante dielétrica $\kappa$, os campos de borda são desprezíveis e a capacitância é
$$C = \frac{\kappa \varepsilon_0 A}{d}, \qquad Q = C \Delta V.$$
Aumentar a área das placas ou inserir um isolante de $\kappa$ maior aumenta a capacitância, enquanto aumentar a separação a diminui.

## Capacitância equivalente em associações em série e em paralelo

Capacitores ligados em **paralelo** compartilham a mesma tensão $\Delta V$ enquanto suas cargas armazenadas se somam ($Q_{\text{tot}} = Q_1 + Q_2$), resultando em
$$C_{\text{par}} = C_1 + C_2 + \cdots + C_n.$$
Capacitores ligados em **série** carregam a mesma magnitude de carga $Q$ em cada placa enquanto suas tensões se somam ($\Delta V_{\text{tot}} = \Delta V_1 + \Delta V_2$), resultando em
$$\frac{1}{C_{\text{ser}}} = \frac{1}{C_1} + \frac{1}{C_2} + \cdots + \frac{1}{C_n}.$$
Para dois capacitores em série, $C_{\text{ser}} = C_1 C_2 / (C_1 + C_2)$, que é sempre menor que o menor capacitor individual.

## Energia eletrostática armazenada em um capacitor

Carregar um capacitor descarregado de $q = 0$ até $q = Q$ exige trabalho externo contra a diferença de potencial crescente $v(q) = q/C$. Integrando $dU = v\,dq$ obtêm-se três formas equivalentes da energia eletrostática armazenada:
$$U = \frac{1}{2} C (\Delta V)^2 = \frac{Q^2}{2C} = \frac{1}{2} Q \Delta V.$$
A tensão constante (bateria conectada), inserir um dielétrico aumenta $C$ e aumenta a energia armazenada $U = \frac{1}{2}C V^2$; a carga constante (capacitor isolado), inserir um dielétrico aumenta $C$ e diminui a energia armazenada $U = Q^2/(2C)$.

## Definição

A capacitância entre dois condutores carregando $+Q$ e $-Q$ a uma diferença de potencial $\Delta V = V_+ - V_- > 0$ é $C = Q/\Delta V$. Sua unidade no SI é o farad ($\text{F} = \text{C/V} = \text{A}^2\cdot\text{s}^4/(\text{kg}\cdot\text{m}^2)$, dimensão $\text{M}^{-1}\cdot\text{L}^{-2}\cdot\text{T}^4\cdot\text{I}^2$). Como $Q$ e $\Delta V$ sempre têm o mesmo sinal por convenção, $C$ é estritamente positivo. A convenção de coordenadas para um capacitor de placas paralelas coloca a placa negativa em $z = 0$ e a placa positiva em $z = d$, de modo que $\mathbf{E} = -(\Delta V/d)\hat{\mathbf{z}}$.

## Dedução

Considere placas paralelas de área $A$ com densidades superficiais de carga $+\sigma = +Q/A$ e $-\sigma = -Q/A$ separadas por uma distância $d$ preenchida com um dielétrico de permissividade $\varepsilon = \kappa\varepsilon_0$. Pela lei de Gauss no interior da região dielétrica (ignorando os efeitos de borda), o campo elétrico é uniforme com magnitude $E = \sigma/\varepsilon = Q/(\kappa\varepsilon_0 A)$. Integrando da placa negativa até a placa positiva obtém-se a diferença de potencial
$$\Delta V = \int_0^d E\,dz = \frac{Q d}{\kappa\varepsilon_0 A}.$$
Dividindo $Q$ por $\Delta V$ elimina-se $Q$ e obtém-se $C = \kappa\varepsilon_0 A / d$. Integrando o trabalho incremental de carregamento $dW = (q/C)\,dq$ de 0 a $Q$ obtém-se $U = Q^2/(2C) = \frac{1}{2}C(\Delta V)^2$, que coincide com $\frac{1}{2}\varepsilon E^2 (Ad)$.

## Exemplo resolvido

Dois capacitores $C_1 = 6,0\,\mu\text{F}$ e $C_2 = 3,0\,\mu\text{F}$ estão ligados em série. Esse par em série é conectado em paralelo com $C_3 = 4,0\,\mu\text{F}$ através de uma bateria de $12\text{ V}$. Determine a capacitância equivalente $C_{\text{eq}}$ e a energia total armazenada $U$.

1. Combine o ramo em série:
$$C_{12} = \frac{C_1 C_2}{C_1 + C_2} = \frac{(6,0)(3,0)}{6,0 + 3,0} = \frac{18,0}{9,0} = 2,0\,\mu\text{F}.$$
2. Some o capacitor em paralelo:
$$C_{\text{eq}} = C_{12} + C_3 = 2,0 + 4,0 = 6,0\,\mu\text{F}.$$
3. Calcule a energia armazenada:
$$U = \frac{1}{2} C_{\text{eq}} V^2 = \frac{1}{2}(6,0 \times 10^{-6}\text{ F})(12\text{ V})^2 = (3,0 \times 10^{-6})(144) = 4,32 \times 10^{-4}\text{ J} = 432\,\mu\text{J}.$$
Verificação de unidades: $\text{F}\cdot\text{V}^2 = (\text{C/V})\cdot\text{V}^2 = \text{C}\cdot\text{V} = \text{J}$.

## Casos limites e validade

- **Limite de campos de borda ($d/\sqrt{A} \not\ll 1$):** Quando a separação entre as placas se aproxima da largura das placas, os campos de borda se expandem para fora e aumentam a capacitância real acima de $\varepsilon_0 A/d$.
- **Limite de ruptura dielétrica:** Todo isolante físico falha quando $E = \Delta V/d$ excede sua rigidez dielétrica $E_{\max}$ (cerca de $3 \times 10^6\text{ V/m}$ para o ar seco), limitando a tensão máxima e a energia que um capacitor pode suportar.

### Erro comum

Aplicar as regras de série/paralelo de resistores aos capacitores somando as capacitâncias em série diretamente, ou esquecer de verificar se o capacitor está desconectado de sua bateria (carga $Q$ constante) ou conectado à sua bateria (tensão $V$ constante) ao alterar a separação entre as placas ou inserir um dielétrico.

## Conceitos relacionados

Esta aula se baseia em Equilíbrio eletrostático em condutores e blindagem e em Energia potencial eletrostática e densidade de energia do campo. Ela fornece a base para os transientes de carga e descarga do circuito RC.
