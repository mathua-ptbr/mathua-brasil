# Arquitetura de controle PID e compromissos de sintonia

O controle proporcional-integral-derivativo combina três ações baseadas no erro que moldam a velocidade de resposta, a precisão em regime permanente e o amortecimento. A função de transferência do PID paralelo soma o ganho proporcional, a ação integral e a ação derivativa. A sintonia troca velocidade e rejeição a perturbações por sobressinal, amplificação de ruído e limites do atuador.

## Definição

Na forma paralela, um controlador PID é $C(s)=K_p+\frac{K_i}{s}+K_d s$, em que $K_p$ é o ganho proporcional, $K_i$ é o ganho integral e $K_d$ é o ganho derivativo. Um controlador PI faz $K_d=0$ e um controlador PD faz $K_i=0$. Na resposta em frequência em $s=j\omega$, o módulo é $|C(j\omega)|=\sqrt{K_p^2+(\omega K_d-K_i/\omega)^2}$. A frequência em que os termos integral e proporcional têm o mesmo módulo é $\omega=K_i/K_p$, chamada de frequência de quebra do PI. Para uma planta de primeira ordem $G(s)=1/(\tau s+1)$ sob controle proporcional $K_p$ com realimentação negativa unitária, a constante de tempo em malha fechada é $\tau/(1+K_p)$. Implementações práticas de PID filtram o termo derivativo para evitar amplificar ruído de alta frequência do sensor e usam anti-windup para impedir o acúmulo integral durante a saturação do atuador.

## Resposta em frequência do PID paralelo

Em uma frequência $\omega$, o termo proporcional é real $K_p$, o termo integral é puramente imaginário $-jK_i/\omega$ e o termo derivativo é $+j\omega K_d$. Somando as partes imaginárias, obtém-se $\omega K_d-K_i/\omega$, e o módulo combina esse valor com $K_p$ pelo teorema de Pitágoras. Quando as partes imaginárias derivativa e integral se cancelam, o módulo é igual a $K_p$ sozinho.

## Controle proporcional de uma planta de primeira ordem

Fechar uma malha de realimentação negativa com ganho proporcional $K_p$ em torno de $G(s)=K/(\tau s+1)$ desloca o polo de malha fechada para $s=-(1+K_pK)/\tau$ quando o ganho DC da planta é $K$. Para ganho unitário da planta, a constante de tempo em malha fechada torna-se $\tau/(1+K_p)$. Um ganho proporcional maior torna a resposta mais rápida e reduz o erro em regime permanente, mas, a partir de certo ponto, a defasagem e os limites do atuador causam oscilação ou saturação.

## Frequência de quebra do PI e ação integral

Para um controlador PI, o termo integral domina abaixo de $\omega=K_i/K_p$ e o termo proporcional domina acima disso. A ação integral adiciona um polo em $s=0$ à malha, elevando o tipo do sistema em uma unidade e eliminando o erro em regime permanente para uma referência degrau constante. Ganho integral excessivo adiciona defasagem perto da frequência de cruzamento, reduz a margem de fase e pode causar oscilação lenta ou windup integral durante a saturação.

## Dedução

Combine os três termos sobre o denominador comum $s$: $C(s)=(K_d s^2+K_p s+K_i)/s$, o que mostra um polo na origem e dois zeros cujas posições dependem dos ganhos. Avaliando em $s=j\omega$, obtém-se $C(j\omega)=K_p+j(\omega K_d-K_i/\omega)$ e, tomando o módulo, chega-se à fórmula do módulo apresentada. Para a malha fechada de primeira ordem, $G(s)=1/(\tau s+1)$ e $T=K_pG/(1+K_pG)=K_p/(\tau s+1+K_p)=[K_p/(1+K_p)]/[\tau s/(1+K_p)+1]$, de modo que a constante de tempo do polo é $\tau/(1+K_p)$. Igualando $|K_i/(j\omega)|=K_p$, obtém-se $\omega=K_i/K_p$.

## Exemplo resolvido

Para $K_p=4$, $K_i=6$, $K_d=1$ e $\omega=2$ rad/s, a parte imaginária é $2\times1-6/2=2-3=-1$, então o módulo é $\sqrt{4^2+(-1)^2}=\sqrt{17}\approx4,12$. Para uma planta $1/(10s+1)$ com ganho proporcional 4, a constante de tempo em malha fechada é $10/(1+4)=2,00$ s. Para um controlador PI com $K_p=5$ e $K_i=20$, a frequência de quebra é $20/5=4,00$ rad/s.

## Contraexemplo

A ação derivativa ideal $K_d s$ é frequentemente tratada como um bloco padrão implementável, mas seu módulo cresce sem limite quando $\omega\to\infty$. Qualquer ruído de medição de alta frequência é, portanto, amplificado arbitrariamente em um controlador PID ideal, e o sinal de controle pode oscilar bruscamente ou saturar. A ação derivativa prática deve incluir um filtro de atenuação de primeira ordem com constante de tempo $T_f$, substituindo $K_d s$ por $K_d s/(1+T_f s)$, o que limita o ganho em alta frequência.

### Erro comum

Um erro frequente é supor que aumentar o ganho proporcional sempre melhora o desempenho; além de certo ponto, ele reduz a margem de fase e causa sobressinal ou saturação do atuador. Outro é negligenciar o windup integral, em que o integrador acumula erro enquanto o atuador está saturado e depois provoca um grande sobressinal quando o erro se inverte. Lembre-se também de que os ganhos do PID na forma paralela não são os mesmos da forma em constantes de tempo $K_p(1+1/(T_i s)+T_d s)$.

## Conceitos relacionados

Esta aula se apoia em Tipo de sistema e erros de rastreamento em regime permanente e Margem de ganho, margem de fase e robustez. Ela prepara para Atrasos de tempo e limitações de zeros no semiplano direito e Filtragem de Kalman-Bucy, LQG e robustez H-infinito.
