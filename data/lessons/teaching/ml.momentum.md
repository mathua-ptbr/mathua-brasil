# Momento e Otimização Adam

**Descida do gradiente simples:** $w_{t+1}=w_t-\eta g_t$. Ela estagna em regiões planas e faz zigue-zague em vales estreitos.

**Momento:** Mantém uma velocidade $v$ que acumula os gradientes passados,

$$v_{t+1}=\beta v_t + g_t, \quad w_{t+1}=w_t-\eta v_{t+1}$$

**Adam:** Combina o momento com o escalonamento adaptativo por parâmetro a partir dos gradientes ao quadrado,

$$m_{t+1}=\beta_1 m_t+(1-\beta_1)g_t,\; v_{t+1}=\beta_2 v_t+(1-\beta_2)g_t^2,\; w_{t+1}=w_t-\eta \frac{m_{t+1}}{\sqrt{v_{t+1}}+\epsilon}$$

## Acelerando pelo Terreno

### A Memória do Momento
$\beta\in[0,1)$ controla a memória: $\beta=0,9$ dá um horizonte de $\approx10$ passos, conduzindo o otimizador através de pontos planos e amortecendo as oscilações.

### A Adaptação do Adam
Cada peso recebe sua própria taxa de aprendizado efetiva $\eta/\sqrt{v}$, de modo que direções esparsas ou íngremes são normalizadas, acelerando a convergência sem agendamento manual.

## Exemplo

Vale de perda: o gradiente alterna $+5,-5$ entre as paredes com $+0,3$ ladeira abaixo. O SGD simples faz zigue-zague; o momento faz a média de $\pm5$ tender a quase zero nas paredes enquanto 0,3 se acumula, avançando de forma constante ladeira abaixo. O Adam reescala ainda mais as paredes para uma descida mais rápida.
